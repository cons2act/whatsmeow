package whatsmeow

import (
	"context"
	"time"

	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

// The server refuses to open a new chat from a hidden-ID addressed message, so the first
// message to a recipient we have no session with has to be addressed by phone number.
func (cli *Client) jaguarSendByPhone(ctx context.Context, to types.JID) bool {
	addresses := []string{to.SignalAddress().String()}
	lid, err := cli.Store.LIDs.GetLIDForPN(ctx, to)
	if err != nil {
		cli.Log.Debugf("Failed to resolve LID for %s: %v", to, err)
	} else if !lid.IsEmpty() {
		addresses = append(addresses, lid.ToNonAD().SignalAddress().String())
	}
	sessions, err := cli.Store.Sessions.GetManySessions(ctx, addresses)
	if err != nil {
		cli.Log.Debugf("Failed to check sessions for %s: %v", to, err)
		return false
	}
	for _, raw := range sessions {
		if len(raw) > 0 {
			return false
		}
	}
	return true
}

func (cli *Client) jaguarCsTokenForSend(ctx context.Context, to types.JID) []byte {
	if to.Server != types.HiddenUserServer {
		return nil
	}
	return cli.generateCsToken(ctx, to)
}

// The server only issues a trusted contact token for a phone number address and returns the
// token in the IQ result.
func (cli *Client) jaguarIssuePrivacyTokenAndSave(storageJID types.JID, senderTimestamp time.Time) {
	ctx := cli.BackgroundEventCtx
	issueJID := storageJID
	if storageJID.Server == types.HiddenUserServer {
		pn, err := cli.Store.LIDs.GetPNForLID(ctx, storageJID)
		if err != nil {
			cli.Log.Debugf("Failed to resolve PN for %s: %v", storageJID, err)
		} else if !pn.IsEmpty() {
			issueJID = pn.ToNonAD()
		}
	}
	result, err := cli.issuePrivacyToken(ctx, issueJID, senderTimestamp)
	if err != nil {
		cli.Log.Errorf("Failed to issue privacy token for %s: %v", storageJID, err)
		return
	}
	cli.setTCTokenSenderTS(storageJID, senderTimestamp)

	entry := store.PrivacyToken{User: storageJID, SenderTimestamp: senderTimestamp}
	existing, err := cli.Store.PrivacyTokens.GetPrivacyToken(ctx, storageJID)
	if err != nil {
		cli.Log.Errorf("Failed to load tctoken for %s: %v", storageJID, err)
		return
	}
	if existing != nil {
		entry = *existing
		entry.SenderTimestamp = senderTimestamp
	}
	if result != nil {
		for _, tokensNode := range result.GetChildren() {
			if tokensNode.Tag != "tokens" {
				continue
			}
			for _, tokenNode := range tokensNode.GetChildren() {
				if tokenNode.Tag != "token" {
					continue
				}
				ag := tokenNode.AttrGetter()
				if ag.String("type") != "trusted_contact" {
					continue
				}
				token, ok := tokenNode.Content.([]byte)
				if !ok || len(token) == 0 {
					continue
				}
				entry.Token = token
				entry.Timestamp = ag.UnixTime("t")
			}
		}
	}
	if len(entry.Token) == 0 {
		return
	}
	if err = cli.Store.PrivacyTokens.PutPrivacyTokens(ctx, entry); err != nil {
		cli.Log.Errorf("Failed to persist privacy token for %s: %v", storageJID, err)
	}
}
