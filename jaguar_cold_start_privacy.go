package whatsmeow

import (
	waBinary "go.mau.fi/whatsmeow/binary"
)

func (cli *Client) jaguarAppendColdPrivacyToken(node *waBinary.Node, tcTokenBytes []byte) {
	if len(tcTokenBytes) > 0 {
		return
	}
	node.Content = append(node.GetChildren(), waBinary.Node{
		Tag:     "privacy",
		Content: []byte{0x9E, 0xE9, 0x65},
	})
}
