// Copyright (c) 2025 Tulir Asokan
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package whatsmeow

import (
	"crypto/hmac"
	"fmt"
	"time"

	"go.mau.fi/libsignal/ecc"
	"google.golang.org/protobuf/proto"

	"go.mau.fi/whatsmeow/proto/waCert"
)

func verifyMobileServerCert(certDecrypted, staticDecrypted []byte) error {
	var cert waCert.NoiseCertificate
	if err := proto.Unmarshal(certDecrypted, &cert); err != nil {
		return fmt.Errorf("failed to unmarshal mobile noise certificate: %w", err)
	}
	detailsRaw := cert.GetDetails()
	signature := cert.GetSignature()
	if len(detailsRaw) == 0 || len(signature) != 64 {
		return fmt.Errorf("invalid mobile noise certificate parts")
	}
	if !ecc.VerifySignature(ecc.NewDjbECPublicKey(WACertPubKey), detailsRaw, [64]byte(signature)) {
		return fmt.Errorf("failed to verify mobile noise certificate signature")
	}
	var details waCert.NoiseCertificate_Details
	if err := proto.Unmarshal(detailsRaw, &details); err != nil {
		return fmt.Errorf("failed to unmarshal mobile noise certificate details: %w", err)
	}
	if len(details.GetKey()) != 32 {
		return fmt.Errorf("unexpected length of mobile cert key %d (expected 32)", len(details.GetKey()))
	}
	if !hmac.Equal(details.GetKey(), staticDecrypted) {
		return fmt.Errorf("mobile cert key doesn't match decrypted static")
	}
	if expires := details.GetExpires(); expires > 0 && time.Now().Unix() > int64(expires) {
		return fmt.Errorf("mobile noise certificate expired")
	}
	return nil
}
