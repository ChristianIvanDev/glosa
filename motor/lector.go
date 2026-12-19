package motor

import (
	"strings"
)

// pedimentoEnCurso junta las líneas de un pedimento, del 500 a la anterior al siguiente 500 o al 801.
type pedimentoEnCurso struct {
	numero string
	inicio int
	fin    int
	lineas []*linea
}

func (p *pedimentoEnCurso) primero(clave string) *linea {
	for _, l := range p.lineas {
		if l.clave == clave {
			return l
		}
	}
	return nil
}

func (p *pedimentoEnCurso) todos(clave string) []*linea {
	var r []*linea
	for _, l := range p.lineas {
		if l.clave == clave {
			r = append(r, l)
		}
	}
	return r
}

// leer separa el texto en registros y campos.
func (val *validador) leer(texto string) {
	crlf := strings.Contains(texto, "\r\n")
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	if strings.HasPrefix(texto, "\uFEFF") {
		texto = strings.TrimPrefix(texto, "\uFEFF")
		val.agrega(Hallazgo{Linea: 1, Nivel: NivelError, Fuente: FuenteLineamientos,
			Mensaje: "El archivo empieza con una marca de orden de bytes (BOM). El formato es texto ASCII: guárdalo sin BOM."})
	}
	renglones := strings.Split(texto, "\n")
	// Un salto de línea al final cierra el último registro; no es un renglón vacío.
	if len(renglones) > 0 && renglones[len(renglones)-1] == "" {
		renglones = renglones[:len(renglones)-1]
	}
	val.rep.Lineas = len(renglones)
	if crlf {
		val.agrega(Hallazgo{Linea: 1, Nivel: NivelError, Fuente: FuenteLineamientos,
			Mensaje: "Los registros terminan en CR+LF (formato de Windows). El separador de registros es solo LF (control-J); el CR queda pegado al último campo."})
	}
	if len(renglones) == 0 {
		val.agrega(Hallazgo{Linea: 1, Nivel: NivelError, Mensaje: "El archivo está vacío."})
		return
	}
	actual := -1
	for i, texto := range renglones {
		l := &linea{num: i + 1, texto: texto, pedIndex: -1}
		val.lineas = append(val.lineas, l)
		if strings.TrimSpace(texto) == "" {
			val.enLinea(l, NivelError, FuenteLineamientos, "Renglón vacío. Cada renglón debe ser un registro.")
			continue
		}
		l.valores = strings.Split(texto, "|")
		l.clave = strings.TrimSpace(l.valores[0])
		l.def = Registros[l.clave]
		// Los registros suelen cerrar con un pipe: el campo vacío que queda al final no cuenta.
		if l.def != nil && len(l.valores) == len(l.def.Campos)+1 && l.valores[len(l.valores)-1] == "" {
			l.valores = l.valores[:len(l.valores)-1]
		}
		if l.clave == "500" {
			val.peds = append(val.peds, &pedimentoEnCurso{numero: strings.TrimSpace(l.v(4)), inicio: l.num, fin: l.num})
			actual = len(val.peds) - 1
		}
		if l.clave == "801" {
			actual = -1
		}
		if actual >= 0 {
			l.pedIndex = actual
			p := val.peds[actual]
			p.lineas = append(p.lineas, l)
			p.fin = l.num
		}
	}
}

// estructura revisa qué registros hay y en qué orden, sin entrar a los campos.
func (val *validador) estructura() {
	fines := 0
	for i, l := range val.lineas {
		if l.clave == "" {
			continue
		}
		if l.def == nil {
			if nombre, ok := Reconocidos[l.clave]; ok {
				val.enLinea(l, NivelAviso, FuenteGlosa, "El registro %s (%s) existe en los lineamientos, pero Glosa no revisa sus campos.", l.clave, strings.ToLower(nombre))
			} else if len(l.clave) != 3 || !soloDigitos(l.clave) {
				val.enCampo(l, 1, NivelError, FuenteLineamientos, "El renglón no empieza con la clave de un registro (tres dígitos seguidos de «|»).")
			} else {
				val.enCampo(l, 1, NivelError, FuenteLineamientos, "No existe el registro %s en los lineamientos.", l.clave)
			}
		}
		if l.clave == "801" {
			fines++
			if fines > 1 {
				val.enLinea(l, NivelError, FuenteLineamientos, "El registro 801 (fin de archivo) es único por archivo y aquí aparece otra vez.")
			} else if i != len(val.lineas)-1 {
				val.enLinea(l, NivelError, FuenteLineamientos, "El registro 801 cierra el archivo: después de él no puede haber más renglones.")
			}
			continue
		}
		if l.pedIndex < 0 && fines == 0 {
			val.enLinea(l, NivelError, FuenteLineamientos, "Este registro está antes del primer 500: todo pedimento empieza con el registro 500.")
		}
	}
	if fines == 0 && len(val.lineas) > 0 {
		val.enLinea(val.lineas[len(val.lineas)-1], NivelError, FuenteLineamientos, "Falta el registro 801 (fin de archivo) en el último renglón.")
	}
	for _, p := range val.peds {
		val.estructuraPedimento(p)
	}
}

var soloVan = map[string][]string{
	"2": {"500", "800"}, // eliminación
	"3": {"500", "800"}, // desistimiento
	"8": {"500"},        // confirmación de pago
}

func (val *validador) estructuraPedimento(p *pedimentoEnCurso) {
	inicio := p.lineas[0]
	mov := inicio.v(2)
	cuenta := map[string]int{}
	for _, l := range p.lineas {
		cuenta[l.clave]++
	}
	if van, ok := soloVan[mov]; ok {
		for _, l := range p.lineas[1:] {
			if !contiene(van, l.clave) {
				val.enLinea(l, NivelError, FuenteLineamientos, "En un movimiento de %s solo se envían los registros %s y el 801.", strings.ToLower(Movimientos[mov]), strings.Join(van, " y "))
			}
		}
		return
	}
	if mov != "1" {
		if _, ok := Movimientos[mov]; ok {
			val.enLinea(inicio, NivelAviso, FuenteGlosa, "Glosa revisa a fondo la estructura del pedimento nuevo (movimiento 1). En un movimiento de %s solo se revisan los campos de cada registro.", strings.ToLower(Movimientos[mov]))
		}
		return
	}
	// Pedimento nuevo
	if cuenta["501"] == 0 {
		val.enLinea(inicio, NivelError, FuenteLineamientos, "Falta el registro 501 (datos generales): es obligatorio y único por pedimento.")
	}
	if cuenta["800"] == 0 {
		val.enLinea(p.lineas[len(p.lineas)-1], NivelError, FuenteLineamientos, "Falta el registro 800 (firma electrónica del pedimento): es obligatorio y único por pedimento.")
	}
	for _, unico := range []string{"501", "800"} {
		if cuenta[unico] > 1 {
			for _, l := range p.todos(unico)[1:] {
				val.enLinea(l, NivelError, FuenteLineamientos, "El registro %s es único por pedimento y aquí aparece otra vez.", unico)
			}
		}
	}
	if len(p.lineas) > 1 && p.lineas[1].clave != "501" && cuenta["501"] > 0 {
		val.enLinea(p.primero("501"), NivelAviso, FuenteLineamientos, "El registro 501 va justo después del 500.")
	}
	clave := ""
	if d := p.primero("501"); d != nil {
		clave = d.v(6)
	}
	if cuenta["551"] == 0 && clave != "CT" {
		val.enLinea(inicio, NivelError, FuenteLineamientos, "El pedimento no tiene partidas: se declara al menos un registro 551.")
	}
	// Orden
	pos := map[string]int{}
	for i, c := range ordenNormal {
		pos[c] = i
	}
	ultimo := -1
	ultimaClave := ""
	for _, l := range p.lineas {
		i, ok := pos[l.clave]
		if !ok {
			continue
		}
		if l.clave == "551" && ultimo >= pos["551"] && ultimo < pos["800"] {
			ultimo, ultimaClave = i, l.clave // empieza otra partida
			continue
		}
		if i < ultimo {
			val.enLinea(l, NivelAviso, FuenteLineamientos, "Registro fuera de orden: el %s va antes del %s en la estructura del pedimento normal.", l.clave, ultimaClave)
			continue
		}
		ultimo, ultimaClave = i, l.clave
	}
	if f := p.primero("800"); f != nil && p.lineas[len(p.lineas)-1] != f {
		val.enLinea(p.lineas[len(p.lineas)-1], NivelAviso, FuenteLineamientos, "El registro 800 (firma) es el último del pedimento.")
	}
}

func contiene(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func soloDigitos(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
