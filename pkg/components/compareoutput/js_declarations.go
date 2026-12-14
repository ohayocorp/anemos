package compareoutput

import (
	"reflect"

	"github.com/ohayocorp/anemos/pkg/core"
	"github.com/ohayocorp/anemos/pkg/js"
)

func RegisterJsDeclarations(jsRuntime *js.JsRuntime) {
	jsRuntime.Variable("compareOutput", "componentType", reflect.ValueOf(componentType))

	jsRuntime.Type(reflect.TypeFor[Replacement]()).JsModule(
		"compareOutput",
	).Fields(
		js.Field("Pattern"),
		js.Field("Replacement"),
	)

	jsRuntime.Type(reflect.TypeFor[Options]()).JsModule(
		"compareOutput",
	).Fields(
		js.Field("ExpectedPath"),
		js.Field("UpdateExpected"),
		js.Field("Replacements"),
	).Constructors(
		js.Constructor(reflect.ValueOf(NewOptions)),
	)

	jsRuntime.Type(reflect.TypeFor[core.Builder]()).JsModule(
		"builder",
	).ExtensionMethods(
		js.ExtensionMethod(reflect.ValueOf(Add)).JsName("compareOutput"),
	)
}
