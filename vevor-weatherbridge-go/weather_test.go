// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2025 Lenucksi
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"testing"
)

type fakeResolver struct {
	ips []net.IP
	err error
}

func (f fakeResolver) LookupIP(context.Context, string, string) ([]net.IP, error) {
	return f.ips, f.err
}

type fakeRoundTripper struct {
	status  int
	lastReq *http.Request
	err     error
}

func (f *fakeRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	f.lastReq = req
	if f.err != nil {
		return nil, f.err
	}
	status := f.status
	if status == 0 {
		status = http.StatusOK
	}
	return &http.Response{
		StatusCode: status,
		Body:       http.NoBody,
		Header:     make(http.Header),
	}, nil
}

func TestBuildWURequest(t *testing.T) {
	params := url.Values{"ID": {"1234567890"}, "tempf": {"50"}}

	req, err := buildWURequest("203.0.113.7", params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := req.URL.Host; got != "203.0.113.7" {
		t.Errorf("host = %q, want the resolved IP", got)
	}
	if got := req.URL.Path; got != WUPath {
		t.Errorf("path = %q", got)
	}
	if got := req.Host; got != WUHost {
		t.Errorf("Host header = %q, want %q", got, WUHost)
	}
	if got := req.URL.Query().Get("tempf"); got != "50" {
		t.Errorf("tempf = %q", got)
	}
}

func TestForwardOverridesCredentials(t *testing.T) {
	rt := &fakeRoundTripper{}
	forwarder := &WUForwarder{
		cfg:      &Config{WUUsername: "mystation", WUPassword: "secret"},
		client:   &http.Client{Transport: rt},
		resolver: fakeResolver{ips: []net.IP{net.ParseIP("203.0.113.7")}},
	}

	forwarder.Forward(url.Values{"ID": {"from-station"}, "PASSWORD": {"station-pass"}, "tempf": {"50"}})

	if rt.lastReq == nil {
		t.Fatal("no request was sent")
	}
	query := rt.lastReq.URL.Query()
	if got := query.Get("ID"); got != "mystation" {
		t.Errorf("ID = %q, want the configured one", got)
	}
	if got := query.Get("PASSWORD"); got != "secret" {
		t.Errorf("PASSWORD = %q, want the configured one", got)
	}
	if got := query.Get("tempf"); got != "50" {
		t.Errorf("payload not forwarded, tempf = %q", got)
	}
}

func TestForwardKeepsStationCredentialsWhenUnset(t *testing.T) {
	rt := &fakeRoundTripper{}
	forwarder := &WUForwarder{
		cfg:      &Config{},
		client:   &http.Client{Transport: rt},
		resolver: fakeResolver{ips: []net.IP{net.ParseIP("203.0.113.7")}},
	}

	forwarder.Forward(url.Values{"ID": {"1234567890"}})

	if got := rt.lastReq.URL.Query().Get("ID"); got != "1234567890" {
		t.Errorf("ID = %q, want the station's own value", got)
	}
}

func TestForwardHandlesResolverFailure(t *testing.T) {
	rt := &fakeRoundTripper{}
	forwarder := &WUForwarder{
		cfg:      &Config{},
		client:   &http.Client{Transport: rt},
		resolver: fakeResolver{err: errors.New("dns down")},
	}

	forwarder.Forward(url.Values{"tempf": {"50"}})

	if rt.lastReq != nil {
		t.Error("a request was sent although resolution failed")
	}
}

func TestForwardHandlesEmptyResolution(t *testing.T) {
	rt := &fakeRoundTripper{}
	forwarder := &WUForwarder{
		cfg:      &Config{},
		client:   &http.Client{Transport: rt},
		resolver: fakeResolver{ips: nil},
	}

	forwarder.Forward(url.Values{"tempf": {"50"}})

	if rt.lastReq != nil {
		t.Error("a request was sent although no IP was resolved")
	}
}

func TestForwardHandlesTransportError(t *testing.T) {
	rt := &fakeRoundTripper{err: errors.New("network unreachable")}
	forwarder := &WUForwarder{
		cfg:      &Config{},
		client:   &http.Client{Transport: rt},
		resolver: fakeResolver{ips: []net.IP{net.ParseIP("203.0.113.7")}},
	}

	forwarder.Forward(url.Values{"tempf": {"50"}})

	if rt.lastReq == nil || rt.lastReq.URL.Query().Get("tempf") != "50" {
		t.Error("the forwarder did not attempt the request")
	}
}

func TestForwardHandlesRejection(t *testing.T) {
	rt := &fakeRoundTripper{status: http.StatusBadGateway}
	forwarder := &WUForwarder{
		cfg:      &Config{},
		client:   &http.Client{Transport: rt},
		resolver: fakeResolver{ips: []net.IP{net.ParseIP("203.0.113.7")}},
	}

	forwarder.Forward(url.Values{"tempf": {"50"}})

	if rt.lastReq == nil {
		t.Error("the forwarder did not attempt the request")
	}
}

func TestNewWUForwarder(t *testing.T) {
	forwarder := NewWUForwarder(&Config{WUUsername: "u", WUPassword: "p"})

	if forwarder == nil || forwarder.client == nil || forwarder.resolver == nil {
		t.Fatal("forwarder is not fully wired")
	}
	if forwarder.client.Timeout == 0 {
		t.Error("client needs a timeout so a dead upstream cannot block the response")
	}
}
