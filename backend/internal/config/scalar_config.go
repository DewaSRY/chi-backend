package config

import (
	"github.com/pakornv/scalar-go"
)

var ScalarConfig = &scalar.Config{
	Theme:                 scalar.Theme(scalar.Dark),
	ShowSidebar:           ptrBool(true),
	HideDownloadButton:    ptrBool(true),
	HideTestRequestButton: ptrBool(false),
	HideSearch:            ptrBool(false),
	DarkMode:              ptrBool(false),
	SearchHotKey:          "s", // custom search hot key
	MetaData: map[string]string{
		"description": "This is the API reference for My Service",
		"version":     "v1.2.3",
	},
}

func ptrBool(b bool) *bool {
	return &b
}
