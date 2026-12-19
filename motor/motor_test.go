package motor

import (
	"os"
	"strconv"
	"strings"
	"testing"

	cat "github.com/ChristianIvanDev/glosa/motor/catalogo"
)

func ejemplo(t *testing.T, nombre string) string {
	t.Helper()
	datos, err := os.ReadFile("../ejemplos/" + nombre)
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
}

// hay dice si algún hallazgo está en esa línea y campo y su mensaje contiene el texto.
func hay(r *Reporte, linea, campo int, texto string) bool {
	for _, h := range r.Hallazgos {
		if h.Linea == linea && h.Campo == campo && strings.Contains(h.Mensaje, texto) {
			return true
		}
	}
	return false
}

func lista(r *Reporte) string {
	var b strings.Builder
	for _, h := range r.Hallazgos {
		b.WriteString("\n  ")
		b.WriteString(h.Nivel + " " + h.Registro + " línea " + itoa(h.Linea) + " campo " + itoa(h.Campo) + ": " + h.Mensaje)
	}
	return b.String()
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestEjemploCorrectoNoTieneHallazgos(t *testing.T) {
	r := Validar(ejemplo(t, "m9999001.352"), "m9999001.352")
	if len(r.Hallazgos) != 0 {
		t.Fatalf("se esperaba un archivo limpio y hay %d hallazgos:%s", len(r.Hallazgos), lista(r))
	}
	if len(r.Pedimentos) != 1 {
		t.Fatalf("pedimentos: %d", len(r.Pedimentos))
	}
	p := r.Pedimentos[0]
	if p.Numero != "6000123" || p.Operacion != "Importación" || p.Clave != "A1" || len(p.Partidas) != 2 {
		t.Errorf("resumen inesperado: %+v", p)
	}
	if p.ValorAduana != 84319+22485 || p.PrecioPagado != 81556+21748 {
		t.Errorf("valores: aduana %d, precio %d", p.ValorAduana, p.PrecioPagado)
	}
	// DTA 854 + PRV 290 + IVA PRV 46 + IVA 13599 + IGI 3373 + IVA 4166, todo en efectivo
	if p.Efectivo != 854+290+46+13599+3373+4166 {
		t.Errorf("efectivo: %d", p.Efectivo)
	}
	if p.AduanaNombre == "" || p.ClaveNombre == "" {
		t.Errorf("faltan los nombres del catálogo: %q %q", p.AduanaNombre, p.ClaveNombre)
	}
}

func TestEjemploExportacionYDesistimiento(t *testing.T) {
	r := Validar(ejemplo(t, "m9999002.352"), "m9999002.352")
	if len(r.Hallazgos) != 0 {
		t.Fatalf("hay hallazgos:%s", lista(r))
	}
	if len(r.Pedimentos) != 2 || r.Pedimentos[1].Movimiento != "Desistimiento" {
		t.Fatalf("pedimentos: %+v", r.Pedimentos)
	}
}

func TestEjemploConErrores(t *testing.T) {
	r := Validar(ejemplo(t, "m9999003.352"), "m9999003.352")
	casos := []struct {
		linea, campo int
		texto        string
	}{
		{1, 5, "Apéndice 1"},
		{2, 2, "misma patente"},
		{2, 6, "Apéndice 2"},
		{2, 9, "forma de un RFC"},
		{2, 17, "peso bruto"},
		{2, 22, "caracteres"},
		{2, 29, "Apéndice 4"},
		{4, 4, "no es una fecha válida"},
		{5, 3, "nivel partida"},
		{6, 11, "decimales con la unidad pieza"},
		{7, 5, "no tiene el 557"},
		{8, 4, "consecutivas"},
		{8, 6, "no es ASCII"},
		{8, 9, "valor en dólares"},
		{9, 3, "misma fracción"},
		{9, 7, "espacios junto al separador"},
		{10, 5, "nivel pedimento"},
		{12, 4, "registros"},
	}
	for _, c := range casos {
		if !hay(r, c.linea, c.campo, c.texto) {
			t.Errorf("falta el hallazgo de la línea %d, campo %d («%s»)", c.linea, c.campo, c.texto)
		}
	}
	if r.Errores < len(casos) {
		t.Errorf("errores: %d", r.Errores)
	}
}

// archivo arma un archivo con el ejemplo correcto cambiando un renglón.
func archivo(t *testing.T, cambia func([]string) []string) *Reporte {
	t.Helper()
	renglones := strings.Split(strings.TrimRight(ejemplo(t, "m9999001.352"), "\n"), "\n")
	return Validar(strings.Join(cambia(renglones), "\n")+"\n", "")
}

func cambiaCampo(renglon string, campo int, valor string) string {
	c := strings.Split(renglon, "|")
	c[campo-1] = valor
	return strings.Join(c, "|")
}

func TestEstructura(t *testing.T) {
	t.Run("sin 801", func(t *testing.T) {
		r := archivo(t, func(l []string) []string { return l[:len(l)-1] })
		if !hay(r, 22, 0, "Falta el registro 801") {
			t.Error(lista(r))
		}
	})
	t.Run("sin 501", func(t *testing.T) {
		r := archivo(t, func(l []string) []string { return append(l[:1:1], l[2:]...) })
		if !hay(r, 1, 0, "Falta el registro 501") {
			t.Error(lista(r))
		}
	})
	t.Run("registro antes del 500", func(t *testing.T) {
		r := archivo(t, func(l []string) []string { return append([]string{"511|6000123|1|NOTA|"}, l...) })
		if !hay(r, 1, 0, "antes del primer 500") {
			t.Error(lista(r))
		}
	})
	t.Run("registro desconocido", func(t *testing.T) {
		r := archivo(t, func(l []string) []string { l[3] = "599|6000123|X|"; return l })
		if !hay(r, 4, 1, "No existe el registro 599") {
			t.Error(lista(r))
		}
	})
	t.Run("campos de menos", func(t *testing.T) {
		r := archivo(t, func(l []string) []string { l[5] = "506|6000123|1"; return l })
		if !hay(r, 6, 0, "lleva 4 campos y este renglón trae 3") {
			t.Error(lista(r))
		}
	})
	t.Run("CRLF", func(t *testing.T) {
		r := Validar(strings.ReplaceAll(ejemplo(t, "m9999001.352"), "\n", "\r\n"), "")
		if !hay(r, 1, 0, "CR+LF") || r.Errores != 1 {
			t.Errorf("errores %d:%s", r.Errores, lista(r))
		}
	})
	t.Run("eliminación con otros registros", func(t *testing.T) {
		r := Validar("500|2|9999|6000123|240|A1B2C3D4|\n506|6000123|2|15122026|\n800|6000123|1|FIRMA|SERIE|\n801|m9999001.352|1|4||\n", "")
		if !hay(r, 2, 0, "solo se envían los registros 500 y 800") {
			t.Error(lista(r))
		}
	})
	t.Run("acuse en un pedimento nuevo", func(t *testing.T) {
		r := archivo(t, func(l []string) []string { l[0] = cambiaCampo(l[0], 6, "A1B2C3D4"); return l })
		if !hay(r, 1, 6, "solo se declara en eliminaciones") {
			t.Error(lista(r))
		}
	})
	t.Run("pedimento duplicado", func(t *testing.T) {
		r := archivo(t, func(l []string) []string {
			fin := l[len(l)-1]
			l = append(l[:len(l)-1], l[:len(l)-1]...)
			return append(l, cambiaCampo(cambiaCampo(fin, 3, "2"), 4, "45"))
		})
		if !hay(r, 23, 4, "ya está en la línea 1") {
			t.Error(lista(r))
		}
	})
}

func TestCampos(t *testing.T) {
	casos := []struct {
		nombre       string
		linea, campo int
		valor, texto string
	}{
		{"obligatorio vacío", 2, 22, "", "obligatorio"},
		{"numérico con letras", 10, 5, "85A", "numérico"},
		{"demasiado largo", 2, 25, "12345678901", "hasta 10 caracteres"},
		{"longitud exacta", 1, 4, "600012", "exactamente 7"},
		{"decimales de más", 2, 11, "18.123456", "hasta 5 decimales"},
		{"tipo de cambio en cero", 2, 11, "0.00000", "cero"},
		{"clave fuera de la lista", 1, 2, "4", "no es una clave válida"},
		{"uso futuro lleno", 2, 16, "X", "uso futuro"},
		{"medio de transporte", 2, 20, "9", "Apéndice 3"},
		{"destino", 2, 21, "4", "Apéndice 15"},
		{"moneda", 5, 6, "XYZ", "Apéndice 5"},
		{"término de facturación", 5, 5, "FAB", "Apéndice 14"},
		{"identificador de partida en el 507", 8, 3, "AL", "nivel partida"},
		{"forma de pago", 10, 4, "1", "Apéndice 13"},
		{"tipo de tasa", 9, 5, "11", "Apéndice 18"},
		{"unidad de medida", 13, 12, "23", "Apéndice 7"},
		{"método de valoración", 13, 17, "7", "Apéndice 11"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := archivo(t, func(l []string) []string { l[c.linea-1] = cambiaCampo(l[c.linea-1], c.campo, c.valor); return l })
			if !hay(r, c.linea, c.campo, c.texto) {
				t.Errorf("falta «%s»:%s", c.texto, lista(r))
			}
		})
	}
}

func TestCuentasDel801(t *testing.T) {
	// El 801 puede contar o no su propio renglón: las dos cuentas se aceptan.
	r := archivo(t, func(l []string) []string { l[len(l)-1] = cambiaCampo(l[len(l)-1], 4, "22"); return l })
	if hay(r, 23, 4, "registros") {
		t.Error(lista(r))
	}
	r = archivo(t, func(l []string) []string { l[len(l)-1] = cambiaCampo(l[len(l)-1], 2, "x9999001.352"); return l })
	if !hay(r, 23, 2, "mppppnnn.ddd") {
		t.Error(lista(r))
	}
	r = Validar(ejemplo(t, "m9999001.352"), "m9999009.352")
	if !hay(r, 23, 2, "debe coincidir") || r.Errores != 0 {
		t.Error(lista(r))
	}
}

func TestCatalogo(t *testing.T) {
	a := cat.A22
	if len(a.Aduanas) < 100 || len(a.ClavesPedimento) < 70 || len(a.Paises) < 240 {
		t.Fatalf("catálogos incompletos: %d aduanas, %d claves, %d países", len(a.Aduanas), len(a.ClavesPedimento), len(a.Paises))
	}
	for _, k := range []string{"A1", "IN", "RT", "V1", "R1", "CT"} {
		if _, ok := a.ClavesPedimento[k]; !ok {
			t.Errorf("falta la clave %s", k)
		}
	}
	if a.Contribuciones["6"].Abreviatura != "IGI/IGE" || a.Contribuciones["1"].Nivel != "G/C" {
		t.Errorf("contribuciones: %+v", a.Contribuciones)
	}
	if _, ok := a.Busca(cat.CatMedios, "07"); !ok {
		t.Error("«07» y «7» son el mismo medio de transporte")
	}
	if len(a.Notas.AduanasSinSeccion) == 0 {
		t.Error("se esperaban las aduanas que el anexo publica sin sección")
	}
}
