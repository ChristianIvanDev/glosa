//go:build js && wasm

// Motor de Glosa compilado a WebAssembly. Expone dos funciones en el navegador:
//
//	glosaValidar(texto, nombreDelArchivo) → JSON con el reporte
//	glosaRegistros() → JSON con el nombre de cada registro y de sus campos
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/ChristianIvanDev/glosa/motor"
)

func main() {
	js.Global().Set("glosaValidar", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 || args[0].Type() != js.TypeString {
			return `{"falla":"Se esperaba el texto del archivo."}`
		}
		nombre := ""
		if len(args) > 1 && args[1].Type() == js.TypeString {
			nombre = args[1].String()
		}
		datos, err := json.Marshal(motor.Validar(args[0].String(), nombre))
		if err != nil {
			return `{"falla":"No se pudo armar el reporte."}`
		}
		return string(datos)
	}))
	js.Global().Set("glosaRegistros", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		datos, _ := json.Marshal(motor.Definiciones())
		return string(datos)
	}))
	select {}
}
