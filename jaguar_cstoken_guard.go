package whatsmeow

func jaguarHasOwnLID(cli *Client) bool {
	return !cli.Store.GetLID().IsEmpty()
}
