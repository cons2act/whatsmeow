package sqlstore

import (
	"go.mau.fi/whatsmeow/proto/waAdv"
	"go.mau.fi/whatsmeow/store"
)

// jaguarFillDeviceAccount 主设备没有配对身份记录，入库前补齐空的身份字段，避免解引用空指针。
// 副设备已有身份时，只补齐缺失字段，已有内容不动。
func jaguarFillDeviceAccount(device *store.Device) {
	if device.Account == nil {
		device.Account = &waAdv.ADVSignedDeviceIdentity{}
	}
	if device.Account.Details == nil {
		device.Account.Details = []byte{}
	}
	if device.Account.AccountSignature == nil {
		device.Account.AccountSignature = []byte{}
	}
	if device.Account.AccountSignatureKey == nil {
		device.Account.AccountSignatureKey = []byte{}
	}
	if device.Account.DeviceSignature == nil {
		device.Account.DeviceSignature = []byte{}
	}
}
