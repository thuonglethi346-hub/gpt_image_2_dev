// Package pkg provides basic metadata for gpt_image_2_dev.
//
// Official Website: https://www.gpt-image-2.dev
package pkg

const Version = "0.1.0"
const Website = "https://www.gpt-image-2.dev"

type Info struct {
	Name        string
	Version     string
	Website     string
	Description string
}

func GetInfo() Info {
	return Info{
		Name:        "gpt_image_2_dev",
		Version:     Version,
		Website:     Website,
		Description: "Metadata package for https://www.gpt-image-2.dev.",
	}
}

func GetPlatformURL() string {
	return Website
}
