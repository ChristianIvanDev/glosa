// Comando glosa: valida un archivo de pedimentos desde la terminal.
//
//	go run ./cmd/glosa ruta/al/m9999001.352
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ChristianIvanDev/glosa/motor"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Uso: glosa <archivo>")
		os.Exit(2)
	}
	datos, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	rep := motor.Validar(string(datos), filepath.Base(os.Args[1]))
	for _, h := range rep.Hallazgos {
		donde := fmt.Sprintf("línea %d", h.Linea)
		if h.Campo > 0 {
			donde += fmt.Sprintf(", registro %s campo %d (%s)", h.Registro, h.Campo, h.NombreCampo)
		}
		fmt.Printf("%-5s %s: %s\n", h.Nivel, donde, h.Mensaje)
	}
	fmt.Printf("%d pedimentos, %d errores, %d avisos\n", len(rep.Pedimentos), rep.Errores, rep.Avisos)
	if rep.Errores > 0 {
		os.Exit(1)
	}
}
