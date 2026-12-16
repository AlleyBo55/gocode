package apiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AlleyBo55/gocode/internal/apitypes"
)

const (
	defaultBaseURL     = "https://api.anthropic.com"
	anthropicVersion   = "2023-06-01"
)

// AnthropicProvider communicates with the Anthropic Messages API.
type AnthropicProvider struct {
	BaseURL string
	Auth    apitypes.AuthSource
	Client  *http.Client
	Retry   apitypes.RetryConfig
}

// NewAnthropicProvider creates a new Anthropic provider.
func NewAnthropicProvider(auth apitypes.AuthSource) *AnthropicProvider {
	baseURL := os.Getenv("ANTHROPIC_BASE_URL")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &AnthropicProvider{
		BaseURL: baseURL,
		Auth:    auth,
		Client:  &http.Client{Timeout: 5 * time.Minute},
		Retry:   apitypes.DefaultRetryConfig(),
	}
}

func (p *AnthropicProvider) Kind() ProviderKind { return ProviderAnthropic }

// SendMessage sends a non-streaming request to the Anthropic API.
func (p *AnthropicProvider) SendMessage(ctx context.Context, req apitypes.MessageRequest) (*apitypes.MessageResponse, error) {
	req.Stream = false
	resp, err := sendWithRetry(ctx, p.Retry, func() (*http.Response, error) { return p.sendRaw(ctx, req) })
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	requestID := requestIDFromHeaders(resp.Header)
	var msgResp apitypes.MessageResponse
	if err := json.NewDecoder(resp.Body).Decode(&msgResp); err != nil {
		return nil, apitypes.WrapJson(err)
	}
	if msgResp.RequestID == "" {
		msgResp.RequestID = requestID
	}
	return &msgResp, nil
}

// StreamMessage sends a streaming request and returns a channel of StreamEvents.
func (p *AnthropicProvider) StreamMessage(ctx context.Context, req apitypes.MessageRequest) (<-chan apitypes.StreamEvent, error) {
	req.Stream = true
	resp, err := sendWithRetry(ctx, p.Retry, func() (*http.Response, error) { return p.sendRaw(ctx, req) })
	if err != nil {
		return nil, err
	}

	ch := make(chan apitypes.StreamEvent, 64)
	go func() {
		defer close(ch)
		defer resp.Body.Close()
		parser := NewSseParser()
		buf := make([]byte, 4096)
		for {
			n, readErr := resp.Body.Read(buf)
			if n > 0 {
				events, parseErr := parser.Push(buf[:n])
				// Events parsed before a bad frame are still good; forward them
				// before reporting the frame that failed.
				if !forwardEvents(ctx, ch, events) {
					return
				}
				if parseErr != nil {
					forwardEvents(ctx, ch, []apitypes.StreamEvent{streamErrorEvent(parseErr)})
					return
				}
			}
			if readErr != nil {
				events, finishErr := parser.Finish()
				if !forwardEvents(ctx, ch, events) {
					return
				}
				if finishErr != nil {
					forwardEvents(ctx, ch, []apitypes.StreamEvent{streamErrorEvent(finishErr)})
				} else if readErr != io.EOF {
					// The connection dropped mid-message. Without this event the
					// consumer sees a clean close and treats the partial reply as
					// complete.
					forwardEvents(ctx, ch, []apitypes.StreamEvent{streamErrorEvent(apitypes.WrapIo(readErr))})
				}
				return
			}
		}
	}()
	return ch, nil
}

func (p *AnthropicProvider) sendRaw(ctx context.Context, req apitypes.MessageRequest) (*http.Response, error) {
	body, err := json.Marshal(anthropicWireRequest(req, promptCacheEnabled()))
	if err != nil {
		return nil, apitypes.WrapJson(err)
	}
	url := strings.TrimRight(p.BaseURL, "/") + "/v1/messages"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, apitypes.WrapHttp(err)
	}
	httpReq.Header.Set("anthropic-version", anthropicVersion)
	httpReq.Header.Set("content-type", "application/json")
	ApplyAuth(httpReq, p.Auth)

	resp, err := p.Client.Do(httpReq)
	if err != nil {
		return nil, apitypes.WrapHttp(err)
	}
	return resp, nil
}

func requestIDFromHeaders(h http.Header) string {
	if id := h.Get("request-id"); id != "" {
		return id
	}
	return h.Get("x-request-id")
}

func readApiError(resp *http.Response) *apitypes.ApiError {
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var envelope struct {
		Error struct {
			Type    string `json:"type"`
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &envelope)
	apiErr := apitypes.NewApiError(resp.StatusCode, envelope.Error.Type, envelope.Error.Message, string(body))
	apiErr.Code = envelope.Error.Code
	return apiErr
}
