package dub_test

import (
	"errors"
	"net/url"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-dub"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{dub.New()}}, laraveltest.Env(map[string]string{
		"DUB_API_KEY": "dub_key",
	}))
	return client, httpclienttest.New(client)
}

func TestCallsTheAPI(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"id": "link_1", "shortLink": "https://dub.sh/x"}))
	ctx := client.Context()
	d := dub.From(ctx)
	link, err := d.CreateLink(ctx, dub.M{"url": "https://acme.com"})
	if err != nil || link["shortLink"] != "https://dub.sh/x" {
		t.Fatalf("create = %v %v", link, err)
	}
	if _, err := d.UpdateLink(ctx, "link_1", dub.M{"archived": true}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.GetLink(ctx, url.Values{"domain": {"dub.sh"}, "key": {"x"}}); err != nil {
		t.Fatal(err)
	}
	if err := d.DeleteLink(ctx, "link_1"); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if sent[0].URL != "https://api.dub.co/links" || sent[0].Header.Get("Authorization") != "Bearer dub_key" {
		t.Errorf("create = %s %v", sent[0].URL, sent[0].Header)
	}
	if sent[1].Method != "PATCH" || string(sent[1].Body) != `{"archived":true}` {
		t.Errorf("update = %s %s", sent[1].Method, sent[1].Body)
	}
	if sent[2].URL != "https://api.dub.co/links/info?domain=dub.sh&key=x" {
		t.Errorf("info = %s", sent[2].URL)
	}
	if sent[3].Method != "DELETE" {
		t.Errorf("delete = %s", sent[3].Method)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*/analytics*", httpclienttest.Text("").WithStatus(429).WithHeader("Retry-After", "12"))
	fake.Respond("*", httpclienttest.JSON(map[string]any{"error": map[string]any{"code": "unprocessable_entity", "message": "Invalid url."}}).WithStatus(422))
	ctx := client.Context()
	d := dub.From(ctx)
	var limited *dub.RateLimitError
	if _, err := d.Analytics(ctx, nil); !errors.As(err, &limited) || limited.RetryAfter != 12*time.Second {
		t.Errorf("analytics = %v", err)
	}
	var apiErr *dub.APIError
	if _, err := d.CreateLink(ctx, dub.M{"url": "nope"}); !errors.As(err, &apiErr) || apiErr.Status != 422 || apiErr.Message != "Invalid url." {
		t.Errorf("create = %v", err)
	}
}
