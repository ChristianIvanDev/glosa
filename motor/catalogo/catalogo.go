// Package catalogo carga los catálogos del Anexo 22 de las RGCE que usa la validación.
//
// Los datos están en anexo22.json, que se extrae del PDF oficial con scripts/catalogos.py.
package catalogo

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed anexo22.json
var crudo []byte

// Identificador es una clave del Apéndice 8: Niveles dice dónde se puede declarar
// (G = a nivel pedimento, registro 507; P = a nivel partida, registro 554).
type Identificador struct {
	Nombre  string `json:"nombre"`
	Niveles string `json:"niveles"`
}

// Contribucion es una clave del Apéndice 12. Nivel combina G (pedimento), P (partida)
// y C (pedimento complementario), p. ej. «P/G».
type Contribucion struct {
	Nombre      string `json:"nombre"`
	Abreviatura string `json:"abreviatura"`
	Nivel       string `json:"nivel"`
}

// Anexo22 son todos los catálogos que se revisan.
type Anexo22 struct {
	Fuente string `json:"fuente"`
	Notas  struct {
		AduanasSinSeccion []string `json:"aduanasSinSeccion"`
	} `json:"notas"`
	Aduanas             map[string]string        `json:"aduanas"`
	ClavesPedimento     map[string]string        `json:"clavesPedimento"`
	MediosTransporte    map[string]string        `json:"mediosTransporte"`
	Paises              map[string]string        `json:"paises"`
	Monedas             map[string]string        `json:"monedas"`
	Unidades            map[string]string        `json:"unidades"`
	Identificadores     map[string]Identificador `json:"identificadores"`
	Contenedores        map[string]string        `json:"contenedores"`
	MetodosValoracion   map[string]string        `json:"metodosValoracion"`
	Contribuciones      map[string]Contribucion  `json:"contribuciones"`
	FormasPago          map[string]string        `json:"formasPago"`
	TerminosFacturacion map[string]string        `json:"terminosFacturacion"`
	Destinos            map[string]string        `json:"destinos"`
	TiposTasa           map[string]string        `json:"tiposTasa"`
}

// A22 son los catálogos ya cargados.
var A22 = cargar()

func cargar() *Anexo22 {
	var a Anexo22
	if err := json.Unmarshal(crudo, &a); err != nil {
		panic("catálogo del Anexo 22 dañado: " + err.Error())
	}
	return &a
}

// Clave de catálogo y apéndice que la define.
type Clave string

const (
	CatAduanas      Clave = "aduanas"
	CatClaves       Clave = "clavesPedimento"
	CatMedios       Clave = "mediosTransporte"
	CatPaises       Clave = "paises"
	CatMonedas      Clave = "monedas"
	CatUnidades     Clave = "unidades"
	CatIdentPed     Clave = "identificadoresPedimento"
	CatIdentPartida Clave = "identificadoresPartida"
	CatContenedores Clave = "contenedores"
	CatMetodos      Clave = "metodosValoracion"
	CatContribucion Clave = "contribuciones"
	CatFormasPago   Clave = "formasPago"
	CatTerminos     Clave = "terminosFacturacion"
	CatDestinos     Clave = "destinos"
	CatTiposTasa    Clave = "tiposTasa"
)

// Apendice es el número del apéndice del Anexo 22 de cada catálogo.
func (c Clave) Apendice() int {
	return map[Clave]int{
		CatAduanas: 1, CatClaves: 2, CatMedios: 3, CatPaises: 4, CatMonedas: 5, CatUnidades: 7,
		CatIdentPed: 8, CatIdentPartida: 8, CatContenedores: 10, CatMetodos: 11, CatContribucion: 12,
		CatFormasPago: 13, CatTerminos: 14, CatDestinos: 15, CatTiposTasa: 18,
	}[c]
}

// Normaliza quita los ceros a la izquierda de las claves numéricas («07» y «7» son la misma).
func Normaliza(v string) string {
	for _, r := range v {
		if r < '0' || r > '9' {
			return v
		}
	}
	n := strings.TrimLeft(v, "0")
	if n == "" {
		return "0"
	}
	return n
}

// Busca la descripción de una clave; ok es falso si no está en el catálogo.
func (a *Anexo22) Busca(c Clave, v string) (string, bool) {
	switch c {
	case CatAduanas:
		d, ok := a.Aduanas[v]
		return d, ok
	case CatClaves:
		d, ok := a.ClavesPedimento[v]
		return d, ok
	case CatPaises:
		d, ok := a.Paises[v]
		return d, ok
	case CatMonedas:
		d, ok := a.Monedas[v]
		return d, ok
	case CatTerminos:
		d, ok := a.TerminosFacturacion[v]
		return d, ok
	case CatIdentPed, CatIdentPartida:
		i, ok := a.Identificadores[v]
		return i.Nombre, ok
	case CatContribucion:
		x, ok := a.Contribuciones[Normaliza(v)]
		return x.Nombre, ok
	}
	m := map[Clave]map[string]string{
		CatMedios: a.MediosTransporte, CatUnidades: a.Unidades, CatContenedores: a.Contenedores,
		CatMetodos: a.MetodosValoracion, CatFormasPago: a.FormasPago, CatDestinos: a.Destinos, CatTiposTasa: a.TiposTasa,
	}[c]
	d, ok := m[Normaliza(v)]
	return d, ok
}
