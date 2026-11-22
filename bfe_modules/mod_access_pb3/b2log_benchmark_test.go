// Copyright (c) 2026 The BFE Authors.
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

package mod_access_pb3

import (
	"fmt"
	"testing"
	"time"

	"github.com/bfenetworks/bfe-access-pb/b2log"
	bfe_access_pb3 "github.com/bfenetworks/bfe-access-pb/bfe_access_pb"
	"github.com/bfenetworks/go-lib/log/log4go"
	"google.golang.org/protobuf/proto"
)

func b2logMsgGenLegacy(pbMsg *bfe_access_pb3.BfeLog) ([]byte, error) {
	msize := proto.Size(pbMsg)
	buf, err := log4go.NewBuffer(b2log.HEADER_SIZE + msize)
	if err != nil {
		return nil, fmt.Errorf("log4go.NewBuffer():%s", err.Error())
	}
	b2log.HeaderWrite(buf, msize)
	rawBytes, err := proto.Marshal(pbMsg)
	if err != nil {
		return nil, fmt.Errorf("proto.Marshal():%s", err.Error())
	}
	n := copy(buf[b2log.HEADER_SIZE:], rawBytes)
	return buf[:b2log.HEADER_SIZE+n], nil
}

func BenchmarkB2logMsgGen(b *testing.B) {
	pbMsg := &bfe_access_pb3.BfeLog{
		Product:   BFE_PRODUCT_ID,
		LogType:   LOG_TYPE_REQ,
		LogTag:    proto.String("req_benchmark"),
		Logid:     proto.Uint64(12345),
		Timestamp: proto.Uint64(uint64(time.Now().Unix())),
	}
	b.Run("legacy", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := b2logMsgGenLegacy(pbMsg); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("append", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := b2logMsgGen(pbMsg); err != nil {
				b.Fatal(err)
			}
		}
	})
}
