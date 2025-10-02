package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Config struct {
	BaseURL    string
	JWTSecret  string
	TokenTTL   time.Duration
	SkipVerify bool
}

type Client struct {
	BaseURL   string
	jwtSecret []byte
	ttl       time.Duration
	http      *http.Client
}

func NewClient(c Config) (*Client, error) {
	tr := &http.Transport{}
	if c.SkipVerify {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // for local/non-HTTPS; prefer HTTPS in cloud
	}
	return &Client{
		BaseURL:   c.BaseURL,
		jwtSecret: []byte(c.JWTSecret),
		ttl:       c.TokenTTL,
		http:      &http.Client{Timeout: 10 * time.Second, Transport: tr},
	}, nil
}

func (c *Client) bearer() (string, error) {
	claims := jwt.MapClaims{
		"name": "terraform-provider-dobiss",
		"exp":  time.Now().Add(c.ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(c.jwtSecret)
	if err != nil {
		return "", err
	}
	return "Bearer " + signed, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequestWithContext(ctx, method, c.BaseURL+path, r)
	auth, err := c.bearer()
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", auth)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%s %s: %d: %s", method, path, resp.StatusCode, string(b))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// API types

type DiscoverResponse struct {
	Groups        []Group        `json:"groups"`
	TempCalendars []TempCalendar `json:"temp_calendars"`
	AudioSources  map[string]map[string]string `json:"audio_sources"`
}

type Group struct {
	Group    GroupInfo `json:"group"`
	Subjects []Subject `json:"subjects"`
}

type GroupInfo struct {
	ID   any    `json:"id"`
	Name string `json:"name"`
}

type Subject struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Channel  string `json:"channel"`
	Type     string `json:"type"`
	Dimmable bool   `json:"dimmable"`
	Tags     string `json:"tags"`
}

type TempCalendar struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (c *Client) Discover(ctx context.Context) (*DiscoverResponse, error) {
	var out DiscoverResponse
	if err := c.do(ctx, http.MethodGet, "/api/local/discover", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type StatusRequest struct {
	Address *int `json:"address,omitempty"`
	Channel *int `json:"channel,omitempty"`
}

func (c *Client) StatusValue(ctx context.Context, address, channel int) (any, error) {
	req := StatusRequest{Address: &address, Channel: &channel}
	var out any
	if err := c.do(ctx, http.MethodGet, "/api/local/status", req, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type ActionRequest struct {
	Address  int         `json:"address"`
	Channel  int         `json:"channel"`
	Action   int         `json:"action"`
	Option1  *int        `json:"option1,omitempty"`
	Option2  *int        `json:"option2,omitempty"`
	DelayOn  *DelayParam `json:"delayon,omitempty"`
	DelayOff *DelayParam `json:"delayoff,omitempty"`
}

type DelayParam struct {
	Value int    `json:"value"`
	Unit  string `json:"unit"` // "s" or "min"
}

type ActionResponse struct {
	NewStatus any `json:"new_status"`
}

func (c *Client) DoAction(ctx context.Context, req ActionRequest) (*ActionResponse, error) {
	var out ActionResponse
	if err := c.do(ctx, http.MethodPost, "/api/local/action", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

