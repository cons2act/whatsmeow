package whatsmeow

// JaguarIncludeDeviceIdentity 判断是否需要附带 device-identity 节点。
// 主设备（UseMobileTransport）发出的 pkmsg 同样必须携带身份记录，
// 否则接收方无法验证发送者账号，会静默丢弃，服务器也不会返回回执。
func (cli *Client) JaguarIncludeDeviceIdentity(isPreKey bool) bool {
	if cli.MessengerConfig != nil {
		return false
	}
	return isPreKey
}
