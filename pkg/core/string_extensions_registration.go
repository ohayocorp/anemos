package core

import (
	"reflect"

	"github.com/ohayocorp/anemos/pkg/js"
	"github.com/ohayocorp/anemos/pkg/util"
)

func registerStringExtensions(jsRuntime *js.JsRuntime) {
	jsRuntime.Function(reflect.ValueOf(util.SHA256)).JsName("sha256").JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.Indent)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.Dedent)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.MultilineString)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.ToKubernetesIdentifier)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.Base64Encode)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.Base64Decode)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.RemovePrefix)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.RemoveSuffix)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.TrimCharacters)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.TrimCharactersStart)).JsModule("stringExtensions")
	jsRuntime.Function(reflect.ValueOf(util.TrimCharactersEnd)).JsModule("stringExtensions")
}
