package models

// Client client model
type Client struct {
	ID     string
	Secret string
	Domain string
	Public bool
	UserID string
}

// GetID client id
func (c *Client) GetID() string {
	_ = "STUB: not implemented"

	// GetSecret client secret
	return ""
}

func (c *Client) GetSecret() string {
	_ = "STUB: not implemented"

	// GetDomain client domain
	return ""
}

func (c *Client) GetDomain() string {
	_ = "STUB: not implemented"

	// IsPublic public
	return ""
}

func (c *Client) IsPublic() bool {
	_ = "STUB: not implemented"

	// GetUserID user id
	return false
}

func (c *Client) GetUserID() string { _ = "STUB: not implemented"; return "" }
