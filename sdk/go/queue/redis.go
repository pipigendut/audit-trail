package queue

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/event"
)

type RedisQueue struct {
	client   *redisClient
	key      string
	capacity int
	closed   atomic.Bool
}

func NewRedisQueue(redisURL, key string, capacity int) *RedisQueue {
	return &RedisQueue{
		client:   newRedisClient(redisURL),
		key:      key,
		capacity: capacity,
	}
}

func (q *RedisQueue) Enqueue(e event.Event) error {
	if q.closed.Load() {
		return ErrQueueClosed
	}

	payload, err := json.Marshal(e)
	if err != nil {
		return err
	}

	const script = `
local len = redis.call("RPUSH", KEYS[1], ARGV[1])
if len > tonumber(ARGV[2]) then
  redis.call("RPOP", KEYS[1])
  return 0
end
return len
`
	raw, err := q.client.call("EVAL", script, 1, q.key, string(payload), strconv.Itoa(q.capacity))
	if err != nil {
		return err
	}
	if n, ok := raw.(int64); ok && n == 0 {
		return ErrQueueFull
	}
	return nil
}

func (q *RedisQueue) Dequeue(batchSize int) []event.Event {
	if q.closed.Load() || batchSize <= 0 {
		return nil
	}

	items := make([]event.Event, 0, batchSize)
	for i := 0; i < batchSize; i++ {
		raw, err := q.client.call("LPOP", q.key)
		if err != nil {
			return items
		}
		if raw == nil {
			break
		}
		str, ok := raw.(string)
		if !ok || str == "" {
			break
		}
		var e event.Event
		if err := json.Unmarshal([]byte(str), &e); err != nil {
			continue
		}
		items = append(items, e)
	}
	return items
}

func (q *RedisQueue) Len() int {
	if q.closed.Load() {
		return 0
	}
	raw, err := q.client.call("LLEN", q.key)
	if err != nil {
		return 0
	}
	if n, ok := raw.(int64); ok {
		return int(n)
	}
	return 0
}

func (q *RedisQueue) Close() {
	if q.closed.CompareAndSwap(false, true) {
		q.client.close()
	}
}

type redisClient struct {
	mu       sync.Mutex
	conn     net.Conn
	addr     string
	password string
	username string
	db       string
	useTLS   bool
}

func newRedisClient(rawURL string) *redisClient {
	parsed, _ := url.Parse(rawURL)
	client := &redisClient{addr: parsed.Host}
	if parsed.Scheme == "rediss" {
		client.useTLS = true
	}
	if parsed.User != nil {
		client.username = parsed.User.Username()
		client.password, _ = parsed.User.Password()
	}
	if parsed.Path != "" && parsed.Path != "/" {
		client.db = strings.TrimPrefix(parsed.Path, "/")
	}
	return client
}

func (c *redisClient) call(args ...any) (any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.callLocked(args...)
}

func (c *redisClient) callLocked(args ...any) (any, error) {
	if err := c.ensureConnLocked(); err != nil {
		return nil, err
	}
	if err := writeCommand(c.conn, args...); err != nil {
		c.closeLocked()
		return nil, err
	}
	return readReply(c.conn)
}

func (c *redisClient) ensureConnLocked() error {
	if c.conn != nil {
		return nil
	}

	if c.addr == "" {
		return errors.New("audit: redis url is required")
	}

	dialer := &net.Dialer{Timeout: 3 * time.Second}
	var conn net.Conn
	var err error
	if c.useTLS {
		conn, err = tls.DialWithDialer(dialer, "tcp", c.addr, &tls.Config{ServerName: hostOnly(c.addr)})
	} else {
		conn, err = dialer.Dial("tcp", c.addr)
	}
	if err != nil {
		return err
	}
	c.conn = conn

	if c.password != "" {
		if c.username != "" {
			if _, err := c.callLocked("AUTH", c.username, c.password); err != nil {
				c.closeLocked()
				return err
			}
		} else {
			if _, err := c.callLocked("AUTH", c.password); err != nil {
				c.closeLocked()
				return err
			}
		}
	}
	if c.db != "" && c.db != "0" {
		if _, err := c.callLocked("SELECT", c.db); err != nil {
			c.closeLocked()
			return err
		}
	}
	return nil
}

func (c *redisClient) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeLocked()
}

func (c *redisClient) closeLocked() {
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
	}
}

func hostOnly(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

func writeCommand(w io.Writer, args ...any) error {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, arg := range args {
		part := fmt.Sprint(arg)
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(part), part)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func readReply(r io.Reader) (any, error) {
	prefix := make([]byte, 1)
	if _, err := io.ReadFull(r, prefix); err != nil {
		return nil, err
	}

	switch prefix[0] {
	case '+':
		line, err := readLine(r)
		if err != nil {
			return nil, err
		}
		return line, nil
	case '-':
		line, err := readLine(r)
		if err != nil {
			return nil, err
		}
		return nil, errors.New(line)
	case ':':
		line, err := readLine(r)
		if err != nil {
			return nil, err
		}
		n, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, err
		}
		return n, nil
	case '$':
		line, err := readLine(r)
		if err != nil {
			return nil, err
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		if n == -1 {
			return nil, nil
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		return string(buf[:n]), nil
	case '*':
		line, err := readLine(r)
		if err != nil {
			return nil, err
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		if n == -1 {
			return nil, nil
		}
		out := make([]any, 0, n)
		for i := 0; i < n; i++ {
			item, err := readReply(r)
			if err != nil {
				return nil, err
			}
			out = append(out, item)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unexpected redis reply prefix: %q", prefix[0])
	}
}

func readLine(r io.Reader) (string, error) {
	buf := make([]byte, 0, 64)
	tmp := make([]byte, 1)
	for {
		if _, err := io.ReadFull(r, tmp); err != nil {
			return "", err
		}
		if tmp[0] == '\r' {
			if _, err := io.ReadFull(r, tmp); err != nil {
				return "", err
			}
			if tmp[0] != '\n' {
				return "", errors.New("audit: invalid redis protocol")
			}
			return string(buf), nil
		}
		buf = append(buf, tmp[0])
	}
}
