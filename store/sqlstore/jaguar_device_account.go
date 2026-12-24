package sqlstore

import (
	"go.mau.fi/whatsmeow/proto/waAdv"
	"go.mau.fi/whatsmeow/store"
)

// jaguarFillDeviceAccount 主设备没有配对身份记录，入库前补齐满足本表约束的默认值。
// 副设备已有合法身份时保持原样。
func jaguarFillDeviceAccount(device *store.Device) {
	if device.Account == nil {
		device.Account = &waAdv.ADVSignedDeviceIdentity{}
	}
	if len(device.Account.Details) == 0 {
		device.Account.Details = []byte{0}
	}
	if len(device.Account.AccountSignature) != 64 {
		device.Account.AccountSignature = make([]byte, 64)
	}
	if len(device.Account.AccountSignatureKey) != 32 {
		device.Account.AccountSignatureKey = make([]byte, 32)
	}
	if len(device.Account.DeviceSignature) != 64 {
		device.Account.DeviceSignature = make([]byte, 64)
	}
}
