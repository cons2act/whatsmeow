package sqlstore

import (
	"go.mau.fi/whatsmeow/proto/waAdv"
	"go.mau.fi/whatsmeow/store"
)

// jaguarFillDeviceAccount 身份记录由调用方提供，这里只保证入库时字段不为空指针。
func jaguarFillDeviceAccount(device *store.Device) {
	if device.Account == nil {
		device.Account = &waAdv.ADVSignedDeviceIdentity{}
	}
}
