// Copyright (c) 2025 Tulir Asokan
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package socket

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"

	"go.mau.fi/whatsmeow/binary/token"
	waLog "go.mau.fi/whatsmeow/util/log"
)

const MobileAddress = "g.whatsapp.net:443"

const WAMobileMagicValue = 5

var WAConnHeaderMobile = []byte{'W', 'A', WAMobileMagicValue, token.DictVersion}

type tcpConnBox struct {
	conn net.Conn
	mu   sync.Mutex
}

func NewMobileFrameSocket(log waLog.Logger) *FrameSocket {
	return &FrameSocket{
		log:    log,
		Header: WAConnHeaderMobile,
		Frames: make(chan []byte),
	}
}

func (fs *FrameSocket) ConnectMobile(ctx context.Context, dial func(context.Context) (net.Conn, error)) error {
	fs.lock.Lock()
	defer fs.lock.Unlock()
	if fs.conn.Load() != nil || fs.rawConn.Load() != nil {
		return ErrSocketAlreadyOpen
	}
	fs.parentCtx = ctx
	fs.cancelCtx, fs.cancel = context.WithCancel(ctx)

	fs.log.Debugf("Dialing mobile socket")
	conn, err := dial(ctx)
	if err != nil {
		fs.cancel()
		return fmt.Errorf("%w: %w", ErrDialFailed, err)
	}
	fs.rawConn.Store(&tcpConnBox{conn: conn})
	go fs.readPumpMobile(conn, ctx)
	return nil
}

func (fs *FrameSocket) sendMobileFrame(data []byte) error {
	raw := fs.rawConn.Load()
	if raw == nil {
		return ErrSocketClosed
	}
	dataLength := len(data)
	if dataLength >= FrameMaxSize {
		return fmt.Errorf("%w (got %d bytes, max %d bytes)", ErrFrameTooLarge, len(data), FrameMaxSize)
	}

	raw.mu.Lock()
	defer raw.mu.Unlock()

	headerLength := len(fs.Header)
	wholeFrame := make([]byte, headerLength+FrameLengthSize+dataLength)
	if headerLength > 0 {
		copy(wholeFrame[:headerLength], fs.Header)
		fs.Header = nil
	}
	wholeFrame[headerLength] = byte(dataLength >> 16)
	wholeFrame[headerLength+1] = byte(dataLength >> 8)
	wholeFrame[headerLength+2] = byte(dataLength)
	copy(wholeFrame[headerLength+FrameLengthSize:], data)

	for len(wholeFrame) > 0 {
		n, err := raw.conn.Write(wholeFrame)
		if err != nil {
			return err
		}
		wholeFrame = wholeFrame[n:]
	}
	return nil
}

func (fs *FrameSocket) readPumpMobile(conn net.Conn, ctx context.Context) {
	fs.log.Debugf("Frame mobile read pump starting %p", fs)
	defer func() {
		fs.log.Debugf("Frame mobile read pump exiting %p", fs)
		go fs.Close(0)
	}()
	buffer := make([]byte, 64*1024)
	for {
		n, err := conn.Read(buffer)
		if n > 0 {
			data := make([]byte, n)
			copy(data, buffer[:n])
			fs.processData(data)
		}
		if err != nil {
			fs.log.Debugf("Frame mobile read pump stopped %p: err=%v closed=%v ctxErr=%v", fs, err, fs.closed.Load(), ctx.Err())
			if !fs.closed.Load() && !errors.Is(ctx.Err(), context.Canceled) && !errors.Is(err, io.EOF) {
				fs.log.Errorf("Error reading from mobile socket: %v", err)
			}
			return
		}
	}
}

func (fs *FrameSocket) closeMobile(raw *tcpConnBox) {
	_ = raw.conn.Close()
}
