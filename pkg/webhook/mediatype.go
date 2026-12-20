package webhook

import (
	"fmt"
	"strings"
)

const (
	mediaTypeFormat   = "application/external.dns.webhook+json;"
	mediaTypeVersion1 = mediaType(mediaTypeFormat + "version=1")
)

func supportedMediaVersions() []string {
	return []string{"1"}
}

type mediaType string

func mediaTypeVersion(v string) mediaType {
	return mediaType(mediaTypeFormat + "version=" + v)
}

func (m mediaType) Is(headerValue string) bool {
	return string(m) == headerValue
}

func checkAndGetMediaTypeHeaderValue(value string) (string, error) {
	versions := supportedMediaVersions()
	for _, v := range versions {
		if mediaTypeVersion(v).Is(value) {
			return v, nil
		}
	}

	supported := make([]string, 0, len(versions))
	for _, v := range versions {
		supported = append(supported, string(mediaTypeVersion(v)))
	}
	return "", fmt.Errorf(
		"unsupported media type version; supported media types are: '%s'",
		strings.Join(supported, ", "),
	)
}
