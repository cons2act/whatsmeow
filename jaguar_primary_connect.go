package whatsmeow

import (
	"context"
	"time"
)

// jaguarAfterPrimarySuccess 主设备连接成功后立即声明在线，
// 不等待后续 prekey 数量查询，避免被服务端判定为被动连接而断开。
func jaguarAfterPrimarySuccess(cli *Client) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := cli.SetPassive(ctx, false); err != nil {
		cli.Log.Warnf("Failed to declare primary device active: %v", err)
	}
}
