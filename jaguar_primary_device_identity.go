package whatsmeow

import (
	"fmt"
	"time"

	"go.mau.fi/libsignal/ecc"
	"go.mau.fi/whatsmeow/proto/waAdv"
	"google.golang.org/protobuf/proto"
)

// JaguarPrimaryDeviceIdentity 用账号身份密钥构造主设备的身份记录。
func JaguarPrimaryDeviceIdentity(identityPrivate, identityPublic []byte) (*waAdv.ADVSignedDeviceIdentity, error) {
	if len(identityPrivate) != 32 || len(identityPublic) != 32 {
		return nil, fmt.Errorf("invalid identity key length: private=%d public=%d", len(identityPrivate), len(identityPublic))
	}
	details, err := proto.Marshal(&waAdv.ADVDeviceIdentity{
		RawID:       proto.Uint32(0),
		Timestamp:   proto.Uint64(uint64(time.Now().Unix())),
		KeyIndex:    proto.Uint32(0),
		AccountType: waAdv.ADVEncryptionType_E2EE.Enum(),
		DeviceType:  waAdv.ADVEncryptionType_E2EE.Enum(),
	})
	if err != nil {
		return nil, fmt.Errorf("encode device identity details: %w", err)
	}
	var privateRaw [32]byte
	copy(privateRaw[:], identityPrivate)
	var publicRaw [32]byte
	copy(publicRaw[:], identityPublic)
	privateKey := ecc.NewDjbECPrivateKey(privateRaw)

	accountMessage := append([]byte{6, 0}, details...)
	accountMessage = append(accountMessage, publicRaw[:]...)
	accountSignature := ecc.CalculateSignature(privateKey, accountMessage)

	deviceMessage := append([]byte{6, 1}, details...)
	deviceMessage = append(deviceMessage, publicRaw[:]...)
	deviceMessage = append(deviceMessage, publicRaw[:]...)
	deviceSignature := ecc.CalculateSignature(privateKey, deviceMessage)

	return &waAdv.ADVSignedDeviceIdentity{
		Details:             details,
		AccountSignatureKey: publicRaw[:],
		AccountSignature:    accountSignature[:],
		DeviceSignature:     deviceSignature[:],
	}, nil
}
