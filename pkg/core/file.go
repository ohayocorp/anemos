package core

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/ohayocorp/anemos/pkg/js"
)

func CheckPathInsideMainScriptDirectory(jsRuntime *js.JsRuntime, filePath string) {
	err := jsRuntime.CheckInsideTheMainScriptDirectory(filePath)
	if err != nil {
		js.Throw(err)
	}
}

// CheckWritablePath applies the runtime's write boundary to all output writers.
func CheckWritablePath(jsRuntime *js.JsRuntime, filePath string) {
	if err := jsRuntime.CheckWritablePath(filePath); err != nil {
		js.Throw(err)
	}
}

func ReadAllText(jsRuntime *js.JsRuntime, filePath string) string {
	return string(ReadAllBytes(jsRuntime, filePath))
}

func ReadAllBytes(jsRuntime *js.JsRuntime, filePath string) []byte {
	if embeddedFilePath, ok := strings.CutPrefix(filePath, "anemos://"); ok {
		for _, module := range jsRuntime.EmbeddedModules {
			// Try to read the file from the embedded module.
			moduleFilePath, ok := strings.CutPrefix(embeddedFilePath, module.ModulePath+"/")
			if !ok {
				continue
			}

			data, err := fs.ReadFile(module.Files, moduleFilePath)
			if err == nil {
				return data
			}
		}

		js.Throw(fmt.Errorf("embedded file %s not found", filePath))
	}

	filePath = filepath.Clean(filePath)
	if err := jsRuntime.CheckReadablePath(filePath); err != nil {
		js.Throw(err)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		js.Throw(err)
	}

	return data
}

func WriteAllText(jsRuntime *js.JsRuntime, filePath string, content string) {
	filePath = filepath.Clean(filePath)
	CheckWritablePath(jsRuntime, filePath)

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		js.Throw(err)
	}
}

func WriteAllBytes(jsRuntime *js.JsRuntime, filePath string, data []byte) {
	filePath = filepath.Clean(filePath)
	CheckWritablePath(jsRuntime, filePath)

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		js.Throw(err)
	}
}

func MainScriptPath(jsRuntime *js.JsRuntime) string {
	return jsRuntime.MainScriptPath
}

func MainScriptDirectory(jsRuntime *js.JsRuntime) string {
	return filepath.Dir(jsRuntime.MainScriptPath)
}

func CurrentScriptPath(jsRuntime *js.JsRuntime) string {
	frames := jsRuntime.GetStackTrace()
	for i := 0; i < len(frames); i++ {
		frame := frames[i]
		fileName := frame.SrcName()
		if fileName != "" && fileName != "<native>" {
			return jsRuntime.OriginalScriptPath(fileName)
		}
	}

	return ""
}

func CurrentScriptDirectory(jsRuntime *js.JsRuntime) string {
	currentScriptPath := CurrentScriptPath(jsRuntime)
	return filepath.Dir(currentScriptPath)
}

func registerFile(jsRuntime *js.JsRuntime) {
	jsRuntime.Function(reflect.ValueOf(ReadAllText)).JsModule("file")
	jsRuntime.Function(reflect.ValueOf(ReadAllBytes)).JsModule("file")
	jsRuntime.Function(reflect.ValueOf(WriteAllText)).JsModule("file")
	jsRuntime.Function(reflect.ValueOf(WriteAllBytes)).JsModule("file")
	jsRuntime.Function(reflect.ValueOf(MainScriptPath)).JsModule("file")
	jsRuntime.Function(reflect.ValueOf(MainScriptDirectory)).JsModule("file")
	jsRuntime.Function(reflect.ValueOf(MainScriptPath)).JsModule("file")
	jsRuntime.Function(reflect.ValueOf(MainScriptDirectory)).JsModule("file")
	jsRuntime.Function(reflect.ValueOf(CurrentScriptPath)).JsModule("file")
	jsRuntime.Function(reflect.ValueOf(CurrentScriptDirectory)).JsModule("file")
}
