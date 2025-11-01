package model

type options struct {
	apiKey string
	model  string
}

func WithAPIKey(apiKey string) func(*options) {
	return func(o *options) {
		o.apiKey = apiKey
	}
}

func WithModel(model string) func(*options) {
	return func(o *options) {
		o.model = model
	}
}
