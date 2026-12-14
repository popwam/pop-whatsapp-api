package rest

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	domainSend "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/send"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

type interactiveSendStub struct {
	domainSend.ISendUsecase
	request domainSend.InteractiveRequest
}

func (s *interactiveSendStub) SendInteractive(_ context.Context, req domainSend.InteractiveRequest) (domainSend.GenericResponse, error) {
	s.request = req
	return domainSend.GenericResponse{MessageID: "test-id", Status: "accepted"}, nil
}

func TestInteractiveRoute(t *testing.T) {
	app := fiber.New()
	s := &interactiveSendStub{}
	InitRestSend(app, s)
	req := httptest.NewRequest("POST", "/send/interactive", strings.NewReader(`{"phone":"15551234567","body":"Choose","buttons":[{"name":"quick_reply","params":{"display_text":"Yes","id":"yes"}}]}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
	require.Equal(t, "Choose", s.request.Body)
	require.Equal(t, "quick_reply", s.request.Buttons[0].Name)
}

func TestInteractiveCopyAsTextRoute(t *testing.T) {
	app := fiber.New()
	s := &interactiveSendStub{}
	InitRestSend(app, s)
	req := httptest.NewRequest("POST", "/send/interactive", strings.NewReader(`{"phone":"15551234567","body":"Your code","copy_as_text":true,"buttons":[{"name":"cta_copy","params":{"display_text":"Copy","copy_code":"012345"}}]}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
	require.True(t, s.request.CopyAsText)
	require.Equal(t, "cta_copy", s.request.Buttons[0].Name)
}
