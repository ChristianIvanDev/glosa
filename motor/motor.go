// Package motor valida el archivo de validación de pedimentos (el «archivo M») contra los
// Lineamientos Técnicos de Registros VOCE-SAAI M3 v9.0 y los catálogos del Anexo 22 de las RGCE.
package motor

import (
	"fmt"
	"sort"
	"strings"

	cat "github.com/ChristianIvanDev/glosa/motor/catalogo"
)

// Nivel de un hallazgo.
const (
	NivelError = "error"
	NivelAviso = "aviso"
)

// Fuentes de las reglas.
const (
	FuenteLineamientos = "Lineamientos VOCE-SAAI M3 v9.0"
	FuenteAnexo22      = "Anexo 22 de las RGCE"
	FuenteGlosa        = "Revisión de Glosa"
)

// Hallazgo es un error o un aviso, con la línea y el campo donde está.
type Hallazgo struct {
	Linea       int    `json:"linea"`
	Registro    string `json:"registro,omitempty"`
	Campo       int    `json:"campo,omitempty"`
	NombreCampo string `json:"nombreCampo,omitempty"`
	Valor       string `json:"valor,omitempty"`
	Nivel       string `json:"nivel"`
	Mensaje     string `json:"mensaje"`
	Fuente      string `json:"fuente"`
	Pedimento   string `json:"pedimento,omitempty"`
}

// Importe de una contribución en el cuadro de liquidación.
type Importe struct {
	Clave       string `json:"clave"`
	Abreviatura string `json:"abreviatura"`
	Nombre      string `json:"nombre"`
	FormaPago   string `json:"formaPago"`
	NombrePago  string `json:"nombrePago"`
	Pesos       int64  `json:"pesos"`
	Nivel       string `json:"nivel"` // "pedimento" (510) o "partidas" (suma de 557)
}

// FechaDeclarada del registro 506.
type FechaDeclarada struct {
	Tipo   string `json:"tipo"`
	Nombre string `json:"nombre"`
	Fecha  string `json:"fecha"` // AAAA-MM-DD
}

// Partida resumida.
type Partida struct {
	Numero      string  `json:"numero"`
	Fraccion    string  `json:"fraccion"`
	Descripcion string  `json:"descripcion"`
	ValorAduana int64   `json:"valorAduana"`
	Precio      int64   `json:"precioPagado"`
	Dolares     float64 `json:"dolares"`
	Linea       int     `json:"linea"`
}

// Pedimento es el resumen de un pedimento del archivo.
type Pedimento struct {
	Numero         string           `json:"numero"`
	Patente        string           `json:"patente"`
	Aduana         string           `json:"aduana"`
	AduanaNombre   string           `json:"aduanaNombre"`
	Movimiento     string           `json:"movimiento"`
	Operacion      string           `json:"operacion"`
	Clave          string           `json:"clave"`
	ClaveNombre    string           `json:"claveNombre"`
	Importador     string           `json:"importador"`
	RFC            string           `json:"rfc"`
	TipoCambio     string           `json:"tipoCambio"`
	PesoBruto      string           `json:"pesoBruto"`
	Incrementables int64            `json:"incrementables"`
	Partidas       []Partida        `json:"partidas"`
	ValorAduana    int64            `json:"valorAduana"`
	PrecioPagado   int64            `json:"precioPagado"`
	Dolares        float64          `json:"dolares"`
	Liquidacion    []Importe        `json:"liquidacion"`
	Efectivo       int64            `json:"efectivo"`
	Fechas         []FechaDeclarada `json:"fechas"`
	Registros      int              `json:"registros"`
	LineaInicio    int              `json:"lineaInicio"`
	LineaFin       int              `json:"lineaFin"`
	Errores        int              `json:"errores"`
	Avisos         int              `json:"avisos"`
}

// Reporte es el resultado completo de validar un archivo.
type Reporte struct {
	Nombre     string      `json:"nombre"`
	Lineas     int         `json:"lineas"`
	Pedimentos []Pedimento `json:"pedimentos"`
	Hallazgos  []Hallazgo  `json:"hallazgos"`
	Errores    int         `json:"errores"`
	Avisos     int         `json:"avisos"`
	Catalogo   string      `json:"catalogo"`
	// Archivo: errores que no son de ningún pedimento (estructura, registro 801).
	ErroresArchivo int `json:"erroresArchivo"`
}

// linea es un renglón ya separado en campos.
type linea struct {
	num      int
	texto    string
	clave    string
	valores  []string // valores[0] es la clave del registro
	def      *Registro
	pedIndex int // pedimento al que pertenece, -1 si ninguno
}

// valor del campo n (contando desde 1), sin espacios alrededor.
func (l *linea) v(n int) string {
	if n-1 < len(l.valores) {
		return strings.TrimSpace(l.valores[n-1])
	}
	return ""
}

type validador struct {
	rep    *Reporte
	lineas []*linea
	peds   []*pedimentoEnCurso
}

func (val *validador) agrega(h Hallazgo) {
	if h.Fuente == "" {
		h.Fuente = FuenteLineamientos
	}
	val.rep.Hallazgos = append(val.rep.Hallazgos, h)
}

// enCampo arma un hallazgo para un campo de una línea.
func (val *validador) enCampo(l *linea, campo int, nivel, fuente, formato string, args ...any) {
	h := Hallazgo{Linea: l.num, Registro: l.clave, Campo: campo, Nivel: nivel, Fuente: fuente, Mensaje: fmt.Sprintf(formato, args...)}
	if l.def != nil && campo >= 1 && campo <= len(l.def.Campos) {
		h.NombreCampo = l.def.Campos[campo-1].Nombre
	}
	if campo >= 1 {
		h.Valor = recorta(l.v(campo), 60)
	}
	if l.pedIndex >= 0 && l.pedIndex < len(val.peds) {
		h.Pedimento = val.peds[l.pedIndex].numero
	}
	val.agrega(h)
}

func (val *validador) enLinea(l *linea, nivel, fuente, formato string, args ...any) {
	val.enCampo(l, 0, nivel, fuente, formato, args...)
}

func recorta(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// Validar revisa el texto de un archivo de validación. nombre es el nombre del archivo
// (puede ir vacío si se pegó el texto) y se compara con el que declara el registro 801.
func Validar(texto, nombre string) *Reporte {
	rep := &Reporte{Nombre: nombre, Catalogo: cat.A22.Fuente, Pedimentos: []Pedimento{}, Hallazgos: []Hallazgo{}}
	val := &validador{rep: rep}
	val.leer(texto)
	val.estructura()
	for _, l := range val.lineas {
		val.campos(l)
	}
	for _, p := range val.peds {
		val.relaciones(p)
	}
	val.finDeArchivo(nombre)
	val.cierra()
	return rep
}

func (val *validador) cierra() {
	rep := val.rep
	sort.SliceStable(rep.Hallazgos, func(i, j int) bool {
		a, b := rep.Hallazgos[i], rep.Hallazgos[j]
		if a.Linea != b.Linea {
			return a.Linea < b.Linea
		}
		return a.Campo < b.Campo
	})
	// Un mismo aviso repetido en la misma línea y campo no aporta nada.
	vistos := map[string]bool{}
	limpios := rep.Hallazgos[:0]
	for _, h := range rep.Hallazgos {
		k := fmt.Sprintf("%d|%d|%s|%s", h.Linea, h.Campo, h.Nivel, h.Mensaje)
		if vistos[k] {
			continue
		}
		vistos[k] = true
		limpios = append(limpios, h)
	}
	rep.Hallazgos = limpios
	for _, p := range val.peds {
		rep.Pedimentos = append(rep.Pedimentos, p.resumen())
	}
	for _, h := range rep.Hallazgos {
		if h.Nivel == NivelError {
			rep.Errores++
		} else {
			rep.Avisos++
		}
		p := val.pedimentoDeLinea(h.Linea)
		if p < 0 {
			if h.Nivel == NivelError {
				rep.ErroresArchivo++
			}
			continue
		}
		if h.Nivel == NivelError {
			rep.Pedimentos[p].Errores++
		} else {
			rep.Pedimentos[p].Avisos++
		}
	}
}

func (val *validador) pedimentoDeLinea(n int) int {
	for i, p := range val.peds {
		if n >= p.inicio && n <= p.fin {
			return i
		}
	}
	return -1
}
