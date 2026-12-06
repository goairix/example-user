package mq

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	mqv2 "github.com/goairix/mq/v2"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"

	"github.com/goairix/example-user/internal/infrastructure/config"
)

func TestDisabledQueueHasNoAdapter(t *testing.T) {
	for _, driver := range []string{"", "memory", "amqp", "redis"} {
		client, err := Init(&config.Config{MessageQueue: config.MessageQueue{Driver: driver}}, false)
		if err != nil || client != nil {
			t.Fatalf("disabled MQ driver %q returned %T, %v", driver, client, err)
		}
	}
}

func TestEnabledQueueRoundTrip(t *testing.T) {
	for _, driver := range []string{"memory", "amqp", "redis"} {
		t.Run(driver, func(t *testing.T) {
			cfg := &config.Config{MessageQueue: config.MessageQueue{Enabled: true, Driver: driver, Prefix: "example-user"}}

			switch driver {
			case "amqp":
				addr := os.Getenv("APP_TEST_AMQP_ADDR")
				if addr == "" {
					t.Skip("APP_TEST_AMQP_ADDR is unset")
				}
				host, port, err := net.SplitHostPort(addr)
				if err != nil {
					t.Fatal(err)
				}
				cfg.MessageQueue.Amqp.Host, cfg.MessageQueue.Amqp.Port = host, port
				cfg.MessageQueue.Amqp.Username, cfg.MessageQueue.Amqp.Password = "guest", "guest"
			case "redis":
				if _, err := Init(cfg, false); err == nil || !strings.Contains(err.Error(), "redis component") {
					t.Fatalf("missing component diagnostic: %v", err)
				}
				return
			}
			testRoundTrip(t, cfg)
		})
	}
}

func testRoundTrip(t *testing.T, cfg *config.Config) {
	t.Helper()
	client, err := Init(cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close(context.Background()) })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	upstream := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{1},
		SpanID:  trace.SpanID{2},
	})
	sub := mqv2.Subscription{Topic: fmt.Sprintf("test.event.%d", time.Now().UnixNano()), Name: "example-user"}
	if err = client.Prepare(ctx, sub); err != nil {
		t.Fatal(err)
	}
	received := make(chan mqv2.Message, 1)
	done := make(chan error, 1)
	go func() {
		done <- client.Run(ctx, sub, func(handlerCtx context.Context, msg mqv2.Message) error {
			if got := trace.SpanContextFromContext(handlerCtx); got.TraceID() != upstream.TraceID() {
				t.Errorf("consumer trace ID = %s, want %s", got.TraceID(), upstream.TraceID())
			}
			received <- msg
			return nil
		})
	}()
	msg, err := mqv2.NewMessage(sub.Topic, []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if err = client.Publish(trace.ContextWithSpanContext(ctx, upstream), msg); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-received:
		if got.ID != msg.ID || string(got.Payload) != "hello" {
			t.Fatalf("unexpected message: %+v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for message")
	}
	cancel()
	select {
	case runErr := <-done:
		if !errors.Is(runErr, context.Canceled) {
			t.Fatalf("Run returned %v, want context cancellation", runErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not stop after cancellation")
	}
}

func TestEnabledQueueRejectsUnknownDriver(t *testing.T) {
	_, err := Init(&config.Config{MessageQueue: config.MessageQueue{Enabled: true, Driver: "unknown"}}, false)
	if err == nil {
		t.Fatal("unknown MQ driver should fail initialization")
	}
}

func TestMQOpenHonorsStartupCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	cfg := &config.Config{MessageQueue: config.MessageQueue{Enabled: true, Driver: "redis"}}
	if _, err := Open(ctx, cfg, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("startup should stop before dialing: %v", err)
	}
}

func TestCancelRabbitStartupClosesHandshake(t *testing.T) {
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()
	deadline := time.Now().Add(3 * time.Second)
	require.NoError(t, listener.SetDeadline(deadline))
	cfg := &config.Config{MessageQueue: config.MessageQueue{
		Enabled: true,
		Driver:  "amqp",
	}}
	cfg.MessageQueue.Amqp.Host, cfg.MessageQueue.Amqp.Port, err = net.SplitHostPort(listener.Addr().String())
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		client, openErr := Open(ctx, cfg, false)
		if client != nil {
			_ = client.Close(ctx)
		}
		done <- openErr
	}()
	socket, err := listener.Accept()
	require.NoError(t, err)
	defer func() { _ = socket.Close() }()
	require.NoError(t, socket.SetReadDeadline(deadline))
	// 等客户端发出 AMQP 协议头，再取消正在等待 broker 响应的握手。
	var header [8]byte
	_, err = io.ReadFull(socket, header[:])
	require.NoError(t, err)
	cancel()
	_, err = socket.Read(header[:])
	require.ErrorIs(t, err, io.EOF)
	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("MQ initialization did not return after cancellation")
	}
}

func TestRabbitURLPreservesCredentialsAndVirtualHost(t *testing.T) {
	cfg := &config.Config{}
	cfg.MessageQueue.Amqp.Host = "rabbit.example"
	cfg.MessageQueue.Amqp.Port = "5672"
	cfg.MessageQueue.Amqp.Username = "user@company"
	cfg.MessageQueue.Amqp.Password = "p@ss:/word"
	cfg.MessageQueue.Amqp.Vhost = "/team/prod"
	parsed, err := amqp.ParseURI(rabbitURL(cfg))
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Host != "rabbit.example" || parsed.Port != 5672 || parsed.Username != "user@company" ||
		parsed.Password != "p@ss:/word" ||
		parsed.Vhost != "/team/prod" {
		t.Fatalf("RabbitMQ URL lost configuration: %+v", parsed)
	}
}
