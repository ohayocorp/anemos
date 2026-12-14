package core

import (
	_ "crypto/sha256" // Register SHA-256 for digest validation.
	_ "crypto/sha512" // Register SHA-384 and SHA-512 for digest validation.
	"fmt"
	"reflect"

	"github.com/distribution/reference"
	"github.com/grafana/sobek"
	"github.com/ohayocorp/anemos/pkg/js"
)

// ParseImage splits a Docker-style image reference into normalized Helm-compatible fields.
func ParseImage(jsRuntime *js.JsRuntime, image string) (*sobek.Object, error) {
	named, err := reference.ParseNormalizedNamed(image)
	if err != nil {
		return nil, fmt.Errorf("invalid image reference %q: %w", image, err)
	}

	named = reference.TagNameOnly(named)
	var tag, digest string

	if tagged, ok := named.(reference.Tagged); ok {
		tag = tagged.Tag()
	}

	if digested, ok := named.(reference.Digested); ok {
		digest = digested.Digest().String()
	}

	result := jsRuntime.Runtime.NewObject()
	result.Set("registry", reference.Domain(named))
	result.Set("repository", reference.Path(named))
	result.Set("tag", tag)
	result.Set("digest", digest)

	return result, nil
}

func registerImageParsing(jsRuntime *js.JsRuntime) {
	jsRuntime.Function(reflect.ValueOf(ParseImage)).JsModule("parsing")
}
