// Copyright (c) 2019 The BFE Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Copyright 2010 The Go Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package bfe_server

import (
	"bytes"
	"testing"
)

import (
	"github.com/bfenetworks/bfe/bfe_bufio"
	"github.com/bfenetworks/bfe/bfe_http"
)

func TestNeedsSniff(t *testing.T) {
	// needsSniff returns true with an empty response.
	r := &response{}
	if got, want := r.needsSniff(), true; got != want {
		t.Errorf("needsSniff = %t; want %t", got, want)
	}
	// needsSniff returns false when Content-Type = nil.
	r.handlerHeader = bfe_http.Header{"Content-Type": nil}
	if got, want := r.needsSniff(), false; got != want {
		t.Errorf("needsSniff empty Content-Type = %t; want %t", got, want)
	}
}

type countingWriter struct {
	bytes.Buffer
	writes int
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.writes++
	return w.Buffer.Write(p)
}

func TestResponseReuseClearsState(t *testing.T) {
	c := &conn{server: &BfeServer{BufioCache: NewBufioCache()}}
	firstReq := &bfe_http.Request{Method: "GET"}
	first := newResponse(c, firstReq)
	first.handlerHeader.Set("X-Old", "value")
	first.wroteHeader = true
	first.wroteContinue = true
	first.contentLength = 10
	first.written = 10
	first.cw.header = first.handlerHeader
	first.cw.length = 10
	first.closeAfterReply = true
	first.handlerDone = true
	c.server.BufioCache.putBufioWriter(first.w)

	secondReq := &bfe_http.Request{Method: "GET"}
	second := newResponse(c, secondReq)
	if second != first {
		t.Fatal("response object was not reused")
	}
	if second.req != secondReq || second.contentLength != -1 {
		t.Error("response was not reinitialized")
	}
	if second.wroteHeader || second.wroteContinue || second.closeAfterReply || second.handlerDone {
		t.Error("response flags were not cleared")
	}
	if second.written != 0 || second.cw.length != 0 || second.cw.header != nil {
		t.Error("response write state was not cleared")
	}
	if len(second.handlerHeader) != 0 {
		t.Error("response headers were not cleared")
	}
}

func TestCopyResponseHeaderAvoidsSecondClone(t *testing.T) {
	dst := &response{handlerHeader: make(bfe_http.Header)}
	src := bfe_http.Header{"Content-Type": {"text/plain"}, "X-Multi": {"one", "two"}}
	copyResponseHeader(dst, src)

	if dst.calledHeader {
		t.Fatal("HTTP/1.1 response header was marked as externally accessed")
	}
	if dst.cw.header == nil {
		t.Fatal("HTTP/1.1 response header was not installed for the chunk writer")
	}
	dst.handlerHeader["Content-Type"][0] = "application/json"
	if got := src["Content-Type"][0]; got != "text/plain" {
		t.Errorf("source header changed to %q", got)
	}
	if got := dst.handlerHeader["X-Multi"][1]; got != "two" {
		t.Errorf("multi-value header = %q, want two", got)
	}
}

func TestChunkWriterFlushesExplicitly(t *testing.T) {
	dst := &countingWriter{}
	res := &response{
		conn: &conn{buf: bfe_bufio.NewReadWriter(nil, bfe_bufio.NewWriterSize(dst, 4096))},
		req:  &bfe_http.Request{Method: "GET"},
	}
	res.cw.res = res
	res.cw.wroteHeader = true

	if _, err := res.cw.Write([]byte("hello")); err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	if dst.writes != 0 {
		t.Fatalf("Write() caused %d network writes, want 0", dst.writes)
	}

	res.cw.flush()
	if dst.writes != 1 {
		t.Fatalf("flush() caused %d network writes, want 1", dst.writes)
	}
	if got := dst.String(); got != "hello" {
		t.Errorf("flushed body = %q, want hello", got)
	}
}
