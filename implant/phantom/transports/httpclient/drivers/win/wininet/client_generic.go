//go:build !windows

package wininet

import "errors"

type Client struct{}

func NewClient() (*Client, error) {
	return &Client{}, errors.New("unsupported OS")
}

func (c *Client) Do(r *Request) (*Response, error) {
	return nil, errors.New("unsupported OS")
}

func (c *Client) Get(url string) (*Response, error) {
	return nil, errors.New("unsupported OS")
}

func (c *Client) Head(url string) (*Response, error) {
	return nil, errors.New("unsupported OS")
}

func (c *Client) Post(
	url string,
	contentType string,
	body []byte,
) (*Response, error) {
	return nil, errors.New("unsupported OS")
}
