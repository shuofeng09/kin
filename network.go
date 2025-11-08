package kin

type Endpoint interface {
	Path() string
	Handler(ctx KContent) error
}
