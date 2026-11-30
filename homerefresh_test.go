package colorfulstage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Encrypted home/refresh bodies captured from the real game client: its full refresh and its lighter one.
const (
	clientFullRefreshBody = "8cdb75af808512537ad8fd79390f6f1f20b06ec047f73e5f19c8853d3ceaed22" +
		"b5683b14a497ed223b54865a1b6dac3295157aac4937cf4b25f84eadfeb9f49d" +
		"81ac91b0be1372fefa14d012da33fcf098dcadfcda0c5512c91d74d45e2ecd53" +
		"3dba579e216c28cc0c3246d49c6d8a8bb7f8c5036f0b0ab0aadbd79febf31c46" +
		"a2f60a8e190ba176784de3e706bc838106d1c50c68e4f228fcc89578c3958d76" +
		"46e5742f5a2e7fbc40f4db97137cc62bed3e7106fddd57206fb7cda9a648ee5e" +
		"bd4d9598a2a58c4e9727b2c3b3307085e90479646aaeaf7b6c8fc191954b41c0" +
		"c4f0063da613b640f335a3173c056104"
	clientLightRefreshBody = "8cdb75af808512537ad8fd79390f6f1fab15de70c3ff1630e820ea9b994e7718" +
		"cfa8cd3748b4f4646dd7860a49be392274b7af400e6986b2102dd6cb15e4518e" +
		"124de503d9a79b1a7bd75ff1d216c55e64992c590ced8a7f0b864e023c4e5740" +
		"77eae22a3bdd45f947ee322f9005ef52d2251899237de508dc179cbc03b50d06" +
		"0d352546bfc67b6f025913d2f19b058019f2997735733cfc46b97f0a6f4fc03c"
)

// fakeHome fakes sign-in plus PUT user/{ownID}/home/refresh, answering 403 for any other id as the real server does.
type fakeHome struct {
	ownID string
	resp  any

	method  string
	path    string
	rawBody []byte
}

func serveHome(t *testing.T, g *fakeHome) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/user/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/auth") {
			reply(t, w, userAuthResponse{SessionToken: "sess", AssetVersion: "live-asset", DataVersion: "live-data"})
			return
		}
		g.method, g.path = r.Method, r.URL.Path
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		g.rawBody = raw
		if r.URL.Path != "/user/"+g.ownID+"/home/refresh" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		reply(t, w, g.resp)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig())
}

func TestHomeRefreshDefaultSendsClientFullBody(t *testing.T) {
	g := &fakeHome{ownID: "100000000000001", resp: HomeRefreshResponse{}}
	c := serveHome(t, g)

	if _, err := c.HomeRefresh(context.Background()); err != nil {
		t.Fatalf("HomeRefresh: %v", err)
	}
	if g.method != http.MethodPut || g.path != "/user/100000000000001/home/refresh" {
		t.Errorf("request = %s %s, want PUT on the own account's home/refresh", g.method, g.path)
	}
	if want := mustDecodeHex(t, clientFullRefreshBody); !bytes.Equal(g.rawBody, want) {
		t.Errorf("body = %x\nwant the client's full refresh %x", g.rawBody, want)
	}
}

func TestHomeRefreshLightTypesSendClientLightBody(t *testing.T) {
	g := &fakeHome{ownID: "100000000000001", resp: HomeRefreshResponse{}}
	c := serveHome(t, g)

	if _, err := c.HomeRefresh(context.Background(), LightRefreshTypes()...); err != nil {
		t.Fatalf("HomeRefresh: %v", err)
	}
	if want := mustDecodeHex(t, clientLightRefreshBody); !bytes.Equal(g.rawBody, want) {
		t.Errorf("body = %x\nwant the client's light refresh %x", g.rawBody, want)
	}
}

func TestHomeRefreshSendsExactlyTheGivenTypes(t *testing.T) {
	g := &fakeHome{ownID: "100000000000001", resp: HomeRefreshResponse{}}
	c := serveHome(t, g)

	if _, err := c.HomeRefresh(context.Background(), RefreshLoginBonus, RefreshWebPayments); err != nil {
		t.Fatalf("HomeRefresh: %v", err)
	}
	var got map[string]any
	if err := unpackResponse(g.rawBody, &got); err != nil {
		t.Fatalf("decrypt request body: %v", err)
	}
	want := map[string]any{
		"refreshableTypes": []any{string(RefreshLoginBonus), string(RefreshWebPayments)},
		"isAdult":          homeRefreshIsAdult,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}
