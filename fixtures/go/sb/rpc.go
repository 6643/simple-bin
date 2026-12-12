package sb

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type RpcErrCode int

const (
	RpcOk               RpcErrCode = 200
	RpcNoConn           RpcErrCode = 0
	RpcTimeout          RpcErrCode = 408
	RpcReqErr           RpcErrCode = 400
	RpcRespErr          RpcErrCode = 500
	RpcNotAuth          RpcErrCode = 401
	RpcNotExist         RpcErrCode = 404
	defaultMaxRespBytes int64      = 4 * 1024 * 1024
)

type Client struct {
	BaseURL       string
	HTTP          *http.Client
	Timeout       time.Duration
	Retries       int
	EnableRetries bool
	MaxRespBytes  int64
	headers       map[string]string
	headersMu     sync.RWMutex
}

func NewClient(baseURL string) *Client {
	baseURL = strings.TrimRight(baseURL, "/")
	return &Client{
		BaseURL:      baseURL,
		HTTP:         &http.Client{},
		Timeout:      5 * time.Second,
		Retries:      3,
		MaxRespBytes: defaultMaxRespBytes,
		headers:      make(map[string]string),
	}
}

func SetClientHeader(c *Client, key, value string) {
	if c == nil {
		return
	}
	c.headersMu.Lock()
	defer c.headersMu.Unlock()
	if c.headers == nil {
		c.headers = make(map[string]string)
	}
	c.headers[key] = value
}
func GetClientHeader(c *Client, key string) string {
	if c == nil {
		return ""
	}
	c.headersMu.RLock()
	defer c.headersMu.RUnlock()
	return c.headers[key]
}
func RemoveClientHeader(c *Client, key string) {
	if c == nil {
		return
	}
	c.headersMu.Lock()
	defer c.headersMu.Unlock()
	delete(c.headers, key)
}

func SetClientAuthorization(c *Client, token string) {
	SetClientHeader(c, "Authorization", "Bearer "+token)
}
func GetClientAuthorization(c *Client) string { return GetClientHeader(c, "Authorization") }
func RemoveClientAuthorization(c *Client)     { RemoveClientHeader(c, "Authorization") }
func IsClientAuthorized(c *Client) bool       { return GetClientAuthorization(c) != "" }

func isTimeout(err error) bool {
	if err == nil {
		return false
	}
	if err == context.DeadlineExceeded {
		return true
	}
	if netErr, ok := err.(interface{ Timeout() bool }); ok && netErr.Timeout() {
		return true
	}
	return false
}

func doClient(c *Client, ctx context.Context, path string, body []byte) ([]byte, RpcErrCode) {
	if c == nil {
		return nil, RpcNoConn
	}
	if ctx == nil {
		ctx = context.Background()
	}
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	maxRetries := 0
	if c.EnableRetries {
		maxRetries = c.Retries
		if maxRetries < 0 {
			maxRetries = 0
		}
	}
	maxRespBytes := c.MaxRespBytes
	if maxRespBytes <= 0 {
		maxRespBytes = defaultMaxRespBytes
	}

	for i := 0; i <= maxRetries; i++ {
		if i > 0 {
			timer := time.NewTimer(time.Duration(i) * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, RpcTimeout
			case <-timer.C:
			}
		}
		reqCtx := ctx
		cancel := func() {}
		if c.Timeout > 0 {
			reqCtx, cancel = context.WithTimeout(ctx, c.Timeout)
		}
		req, reqErr := http.NewRequestWithContext(reqCtx, "POST", c.BaseURL+path, bytes.NewReader(body))
		if reqErr != nil {
			cancel()
			return nil, RpcNoConn
		}
		c.headersMu.RLock()
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}
		c.headersMu.RUnlock()
		if req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/octet-stream")
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			cancel()
			if isTimeout(err) && i < maxRetries {
				continue
			}
			if isTimeout(err) {
				return nil, RpcTimeout
			}
			return nil, RpcNoConn
		}
		if resp.StatusCode == http.StatusRequestTimeout && i < maxRetries {
			resp.Body.Close()
			cancel()
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			cancel()
			return nil, RpcErrCode(resp.StatusCode)
		}
		readLimit := maxRespBytes
		if readLimit < (1<<63 - 1) {
			readLimit++
		}
		b, readErr := io.ReadAll(io.LimitReader(resp.Body, readLimit))
		closeErr := resp.Body.Close()
		if readErr != nil || closeErr != nil {
			cancel()
			if isTimeout(readErr) || isTimeout(closeErr) || reqCtx.Err() == context.DeadlineExceeded || ctx.Err() == context.DeadlineExceeded {
				if i < maxRetries {
					continue
				}
				return nil, RpcTimeout
			}
			return nil, RpcRespErr
		}
		cancel()
		if readLimit > maxRespBytes && int64(len(b)) > maxRespBytes {
			return nil, RpcRespErr
		}
		return b, RpcOk
	}
	if ctx.Err() == context.DeadlineExceeded {
		return nil, RpcTimeout
	}
	return nil, RpcNoConn
}

// CallUserGetAbc 获取用户的id
func CallUserGetAbc(c *Client, ctx context.Context) (result OrderStatus, errCode RpcErrCode) {
	var buf bytes.Buffer

	body, status := doClient(c, ctx, "/user.get_abc", buf.Bytes())
	if status != RpcOk {
		return result, status
	}
	respBuf := bytes.NewBuffer(body)
	{
		value, err := GetU8(respBuf)
		if err != nil {
			return result, RpcRespErr
		}
		item := OrderStatus(value)
		if !isOrderStatus(item) {
			return result, RpcRespErr
		}
		result = item
	}
	if respBuf.Len() != 0 {
		return result, RpcRespErr
	}
	return result, status
}

// CallUserGetAbcd 获取abcd
func CallUserGetAbcd(c *Client, ctx context.Context, page uint8, size uint8) (result OrderStatus, errCode RpcErrCode) {
	var buf bytes.Buffer
	{
		if err := SetU8(&buf, page); err != nil {
			return result, RpcReqErr
		}
	}
	{
		if err := SetU8(&buf, size); err != nil {
			return result, RpcReqErr
		}
	}

	body, status := doClient(c, ctx, "/user.get_abcd", buf.Bytes())
	if status != RpcOk {
		return result, status
	}
	respBuf := bytes.NewBuffer(body)
	{
		value, err := GetU8(respBuf)
		if err != nil {
			return result, RpcRespErr
		}
		item := OrderStatus(value)
		if !isOrderStatus(item) {
			return result, RpcRespErr
		}
		result = item
	}
	if respBuf.Len() != 0 {
		return result, RpcRespErr
	}
	return result, status
}

// CallUserSetSimInfo 设置sim信息
// 无返回值
func CallUserSetSimInfo(c *Client, ctx context.Context, info *SimInfo) (errCode RpcErrCode) {
	var buf bytes.Buffer
	{
		if err := SetSimInfo(&buf, info); err != nil {
			return RpcReqErr
		}
	}

	body, status := doClient(c, ctx, "/user.set_sim_info", buf.Bytes())
	if status != RpcOk {
		return status
	}
	if len(body) != 0 {
		return RpcRespErr
	}
	return status
}

// CallMapEcho map input and output exercise recursive RPC values
func CallMapEcho(c *Client, ctx context.Context, values map[string]uint32) (result map[string]uint32, errCode RpcErrCode) {
	var buf bytes.Buffer
	{
		if err := func() error {
			state, err := ListCountState(len(values))
			if err != nil {
				return err
			}
			if err := SetU8(&buf, state); err != nil {
				return err
			}
			if state == 1 {
				return SetMapBody(&buf, values, func(key string) ([]byte, error) {
					var keyBuf bytes.Buffer
					if err := SetText(&keyBuf, key); err != nil {
						return nil, err
					}
					return keyBuf.Bytes(), nil
				}, func(valueBuf *bytes.Buffer, value uint32) error { return SetU32(valueBuf, value) })
			}
			return nil
		}(); err != nil {
			return result, RpcReqErr
		}
	}

	body, status := doClient(c, ctx, "/map.echo", buf.Bytes())
	if status != RpcOk {
		return result, status
	}
	respBuf := bytes.NewBuffer(body)
	{
		value, err := func() (map[string]uint32, error) {
			state, err := GetU8(respBuf)
			if err != nil {
				return nil, err
			}
			if state == 0 {
				return nil, nil
			}
			if state != 1 {
				return nil, fmt.Errorf("invalid map state: %d", state)
			}
			count, err := GetU8(respBuf)
			if err != nil {
				return nil, err
			}
			if count == 0 {
				return nil, fmt.Errorf("non-empty map has zero count")
			}
			return GetMapBody(respBuf, int(count), func(keyBuf *bytes.Buffer) (string, error) { return GetText(keyBuf) }, func(valueBuf *bytes.Buffer) (uint32, error) { return GetU32(valueBuf) })
		}()
		if err != nil {
			return result, RpcRespErr
		}
		result = value
	}
	if respBuf.Len() != 0 {
		return result, RpcRespErr
	}
	return result, status
}

func CallMapGetNested(c *Client, ctx context.Context) (result map[string][]map[uint8]string, errCode RpcErrCode) {
	var buf bytes.Buffer

	body, status := doClient(c, ctx, "/map.get_nested", buf.Bytes())
	if status != RpcOk {
		return result, status
	}
	respBuf := bytes.NewBuffer(body)
	{
		value, err := func() (map[string][]map[uint8]string, error) {
			state, err := GetU8(respBuf)
			if err != nil {
				return nil, err
			}
			if state == 0 {
				return nil, nil
			}
			if state != 1 {
				return nil, fmt.Errorf("invalid map state: %d", state)
			}
			count, err := GetU8(respBuf)
			if err != nil {
				return nil, err
			}
			if count == 0 {
				return nil, fmt.Errorf("non-empty map has zero count")
			}
			return GetMapBody(respBuf, int(count), func(keyBuf *bytes.Buffer) (string, error) { return GetText(keyBuf) }, func(valueBuf *bytes.Buffer) ([]map[uint8]string, error) {
				state, err := GetU8(valueBuf)
				if err != nil {
					return nil, err
				}
				if state == 0 {
					return []map[uint8]string{}, nil
				}
				if state != 1 {
					return nil, fmt.Errorf("invalid list state: %d", state)
				}
				count, err := GetU8(valueBuf)
				if err != nil {
					return nil, err
				}
				if count == 0 {
					return nil, fmt.Errorf("non-empty list has zero count")
				}
				return GetValueList(valueBuf, int(count), func(itemBuf *bytes.Buffer) (map[uint8]string, error) {
					state, err := GetU8(itemBuf)
					if err != nil {
						return nil, err
					}
					if state == 0 {
						return nil, nil
					}
					if state != 1 {
						return nil, fmt.Errorf("invalid map state: %d", state)
					}
					count, err := GetU8(itemBuf)
					if err != nil {
						return nil, err
					}
					if count == 0 {
						return nil, fmt.Errorf("non-empty map has zero count")
					}
					return GetMapBody(itemBuf, int(count), func(keyBuf *bytes.Buffer) (uint8, error) { return GetU8(keyBuf) }, func(valueBuf *bytes.Buffer) (string, error) { return GetText(valueBuf) })
				})
			})
		}()
		if err != nil {
			return result, RpcRespErr
		}
		result = value
	}
	if respBuf.Len() != 0 {
		return result, RpcRespErr
	}
	return result, status
}

// CallNullableEcho Nullable direct API typed values
func CallNullableEcho(c *Client, ctx context.Context, value *uint32, values map[string]uint32) (result *uint32, errCode RpcErrCode) {
	var buf bytes.Buffer
	{
		if value == nil {
			if err := SetU8(&buf, 0x80); err != nil {
				return result, RpcReqErr
			}
		} else {
			if err := SetU8(&buf, 0); err != nil {
				return result, RpcReqErr
			}
			{
				if err := SetU32(&buf, *value); err != nil {
					return result, RpcReqErr
				}
			}
		}
	}
	{
		if err := func() error {
			state, err := ListCountState(len(values))
			if err != nil {
				return err
			}
			if err := SetU8(&buf, state); err != nil {
				return err
			}
			if state == 1 {
				return SetMapBody(&buf, values, func(key string) ([]byte, error) {
					var keyBuf bytes.Buffer
					if err := SetText(&keyBuf, key); err != nil {
						return nil, err
					}
					return keyBuf.Bytes(), nil
				}, func(valueBuf *bytes.Buffer, value uint32) error { return SetU32(valueBuf, value) })
			}
			return nil
		}(); err != nil {
			return result, RpcReqErr
		}
	}

	body, status := doClient(c, ctx, "/nullable.echo", buf.Bytes())
	if status != RpcOk {
		return result, status
	}
	respBuf := bytes.NewBuffer(body)
	{
		marker, err := GetU8(respBuf)
		if err != nil {
			return result, RpcRespErr
		}
		if marker == 0x80 {
			result = nil
		} else if marker != 0 {
			return result, RpcRespErr
		} else {
			nullableDecoded := new(uint32)
			{
				value, err := GetU32(respBuf)
				if err != nil {
					return result, RpcRespErr
				}
				*nullableDecoded = value
			}
			result = nullableDecoded
		}
	}
	if respBuf.Len() != 0 {
		return result, RpcRespErr
	}
	return result, status
}

func CallNullableEchoEmpty(c *Client, ctx context.Context, values map[string]string) (result map[string]string, errCode RpcErrCode) {
	var buf bytes.Buffer
	{
		if err := func() error {
			state, err := ListCountState(len(values))
			if err != nil {
				return err
			}
			if err := SetU8(&buf, state); err != nil {
				return err
			}
			if state == 1 {
				return SetMapBody(&buf, values, func(key string) ([]byte, error) {
					var keyBuf bytes.Buffer
					if err := SetText(&keyBuf, key); err != nil {
						return nil, err
					}
					return keyBuf.Bytes(), nil
				}, func(valueBuf *bytes.Buffer, value string) error { return SetText(valueBuf, value) })
			}
			return nil
		}(); err != nil {
			return result, RpcReqErr
		}
	}

	body, status := doClient(c, ctx, "/nullable.echo_empty", buf.Bytes())
	if status != RpcOk {
		return result, status
	}
	respBuf := bytes.NewBuffer(body)
	{
		value, err := func() (map[string]string, error) {
			state, err := GetU8(respBuf)
			if err != nil {
				return nil, err
			}
			if state == 0 {
				return nil, nil
			}
			if state != 1 {
				return nil, fmt.Errorf("invalid map state: %d", state)
			}
			count, err := GetU8(respBuf)
			if err != nil {
				return nil, err
			}
			if count == 0 {
				return nil, fmt.Errorf("non-empty map has zero count")
			}
			return GetMapBody(respBuf, int(count), func(keyBuf *bytes.Buffer) (string, error) { return GetText(keyBuf) }, func(valueBuf *bytes.Buffer) (string, error) { return GetText(valueBuf) })
		}()
		if err != nil {
			return result, RpcRespErr
		}
		result = value
	}
	if respBuf.Len() != 0 {
		return result, RpcRespErr
	}
	return result, status
}

// CallGetCount 获取数量
func CallGetCount(c *Client, ctx context.Context, page uint8) (result uint8, errCode RpcErrCode) {
	var buf bytes.Buffer
	{
		if err := SetU8(&buf, page); err != nil {
			return result, RpcReqErr
		}
	}

	body, status := doClient(c, ctx, "/get_count", buf.Bytes())
	if status != RpcOk {
		return result, status
	}
	respBuf := bytes.NewBuffer(body)
	{
		value, err := GetU8(respBuf)
		if err != nil {
			return result, RpcRespErr
		}
		result = value
	}
	if respBuf.Len() != 0 {
		return result, RpcRespErr
	}
	return result, status
}

// CallGetBin 获取bin
func CallGetBin(c *Client, ctx context.Context, page uint8) (result []byte, errCode RpcErrCode) {
	var buf bytes.Buffer
	{
		if err := SetU8(&buf, page); err != nil {
			return result, RpcReqErr
		}
	}

	body, status := doClient(c, ctx, "/get_bin", buf.Bytes())
	if status != RpcOk {
		return result, status
	}
	respBuf := bytes.NewBuffer(body)
	{
		value, err := GetBin(respBuf)
		if err != nil {
			return result, RpcRespErr
		}
		result = value
	}
	if respBuf.Len() != 0 {
		return result, RpcRespErr
	}
	return result, status
}
