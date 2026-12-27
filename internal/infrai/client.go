package infrai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	key     string
	http    *http.Client
}

type Tenant struct {
	Slug        string
	Hostname    string
	Target      string
	AssetKey    string
	AssetBucket string
}

type Envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type Result struct {
	ZoneID   string `json:"zone_id"`
	Hostname string `json:"hostname"`
	AssetURL string `json:"asset_url"`
}

func NewClient(baseURL, key string, httpClient *http.Client) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), key: key, http: httpClient}
}

func (c *Client) ProvisionTenant(ctx context.Context, tenant Tenant) (Result, error) {
	zone, err := c.addDomain(ctx, tenant.Hostname)
	if err != nil {
		return Result{}, err
	}
	if err = c.upsertRecord(ctx, zone, "CNAME", "@", tenant.Target); err != nil {
		return Result{}, err
	}
	presign, err := c.presign(ctx, tenant.AssetBucket, tenant.AssetKey)
	if err != nil {
		return Result{}, err
	}
	return Result{ZoneID: zone, Hostname: tenant.Hostname, AssetURL: presign}, nil
}

func (c *Client) addDomain(ctx context.Context, domain string) (string, error) {
	var out struct {
		ZoneID string `json:"zone_id"`
	}
	err := c.call(ctx, http.MethodPost, "/v1/dns/domain/add", map[string]string{"domain": domain}, &out)
	return out.ZoneID, err
}

func (c *Client) upsertRecord(ctx context.Context, zoneID, recordType, name, content string) error {
	body := recordPayload(zoneID, recordType, name, content)
	return c.call(ctx, http.MethodPut, "/v1/dns/record/upsert", body, &struct{}{})
}

func recordPayload(zoneID, recordType, name, content string) map[string]string {
	return map[string]string{"zone_id": zoneID, "record_type": recordType, "name": name, "content": content}
}

func (c *Client) presign(ctx context.Context, bucket, key string) (string, error) {
	// The same client key covers storage.object.presign and DNS provisioning.
	path := "/v1/storage/object/presign/" + url.PathEscape(bucket) + "/" + url.PathEscape(key)
	body := map[string]any{"op": "get", "expires_seconds": 900, "response_disposition": "attachment"}
	var out struct {
		URL string `json:"url"`
	}
	err := c.call(ctx, http.MethodPost, path, body, &out)
	return out.URL, err
}

func (c *Client) call(ctx context.Context, method, path string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}
		var envelope Envelope
		if err = json.Unmarshal(data, &envelope); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
		if !envelope.OK {
			return fmt.Errorf("infrai request rejected: %s", string(envelope.Error))
		}
		if resp.StatusCode == http.StatusTooManyRequests && attempt < 2 {
			delay := time.Duration(1<<attempt) * time.Second
			if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
				if seconds, parseErr := strconv.Atoi(retryAfter); parseErr == nil {
					delay = time.Duration(seconds) * time.Second
				}
			}
			time.Sleep(delay)
			continue
		}
		if resp.StatusCode >= 500 {
			return fmt.Errorf("service response: %s", resp.Status)
		}
		if out != nil && len(envelope.Data) > 0 {
			return json.Unmarshal(envelope.Data, out)
		}
		return nil
	}
	return fmt.Errorf("request retry budget exhausted")
}
