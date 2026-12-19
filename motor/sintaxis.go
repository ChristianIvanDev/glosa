package motor

import (
	"fmt"
	"strings"
	"time"

	cat "github.com/ChristianIvanDev/glosa/motor/catalogo"
)

// campos revisa cada campo de un registro: cuántos trae, tipo, longitud, obligatoriedad y catálogo.
func (val *validador) campos(l *linea) {
	if l.def == nil {
		return
	}
	esperados := len(l.def.Campos)
	trae := len(l.valores)
	if trae > esperados {
		val.enLinea(l, NivelError, FuenteLineamientos, "El registro %s lleva %d campos y este renglón trae %d.", l.clave, esperados, trae)
	} else if trae < esperados {
		val.enLinea(l, NivelError, FuenteLineamientos, "El registro %s lleva %d campos y este renglón trae %d: faltan separadores «|».", l.clave, esperados, trae)
	}
	for i := 1; i < esperados && i < trae; i++ {
		val.campo(l, i+1, l.def.Campos[i], l.valores[i])
	}
}

func (val *validador) campo(l *linea, num int, c Campo, crudo string) {
	err := func(formato string, args ...any) {
		val.enCampo(l, num, NivelError, FuenteLineamientos, formato, args...)
	}
	v := strings.TrimSpace(crudo)
	if v != crudo {
		err("Hay espacios junto al separador «|». Los lineamientos piden los campos sin espacios junto a los pipes.")
	}
	if i := noASCII(v); i >= 0 {
		err("El carácter «%c» no es ASCII. El archivo es texto ASCII: sin acentos, eñes ni comillas tipográficas.", []rune(v)[i])
		return
	}
	if c.Decl == UsoFuturo {
		if v != "" {
			err("Este campo es de uso futuro y se declara vacío.")
		}
		return
	}
	if v == "" {
		if c.Decl == Obligatoria {
			err("Es obligatorio y viene vacío.")
		}
		return
	}
	if len(c.Valores) > 0 && !contiene(c.Valores, cat.Normaliza(v)) && !contiene(c.Valores, v) {
		err("«%s» no es una clave válida. Las claves posibles son %s.", v, strings.Join(c.Valores, ", "))
		return
	}
	switch c.Tipo {
	case Numerico:
		if !soloDigitos(v) {
			err("Es numérico y trae «%s».", recorta(v, 20))
			return
		}
	case Decimal:
		ent, decs, ok := partesDecimal(v)
		if !ok {
			err("Es un número con hasta %d enteros y %d decimales, y trae «%s».", c.Ent, c.Dec, recorta(v, 20))
			return
		}
		if len(ent) > c.Ent {
			err("Admite hasta %d dígitos enteros y trae %d.", c.Ent, len(ent))
		}
		if len(decs) > c.Dec {
			err("Admite hasta %d decimales y trae %d.", c.Dec, len(decs))
		}
		if c.NoCero && strings.Trim(ent+decs, "0") == "" {
			err("No puede declararse en cero.")
		}
		return
	case Fecha:
		if _, ok := fecha(v); !ok {
			err("La fecha va como DDMMAAAA y «%s» no es una fecha válida.", v)
		}
		return
	case Alfanumerico:
		if c.SinEspeciales && strings.ContainsAny(v, "'\"*-_") {
			err("No se permiten los caracteres ' \" * - _ en este campo.")
		}
	}
	if c.Exacta && len(v) != c.Long {
		err("Debe tener exactamente %d caracteres y trae %d.", c.Long, len(v))
	} else if len(v) > c.Long {
		err("Admite hasta %d caracteres y trae %d.", c.Long, len(v))
	}
	if c.NoCero && strings.Trim(v, "0") == "" {
		err("No puede declararse en cero.")
	}
	if c.Cat != "" {
		val.catalogo(l, num, c, v)
	}
}

func (val *validador) catalogo(l *linea, num int, c Campo, v string) {
	if _, ok := cat.A22.Busca(c.Cat, v); !ok {
		extra := ""
		if c.Cat == cat.CatAduanas {
			extra = " Recuerda que son tres caracteres: la aduana (dos dígitos) y la sección (uno)."
		}
		val.enCampo(l, num, NivelError, FuenteAnexo22, "«%s» no está en el Apéndice %d del Anexo 22 (%s).%s", v, c.Cat.Apendice(), nombreCatalogo[c.Cat], extra)
		return
	}
	switch c.Cat {
	case cat.CatIdentPed, cat.CatIdentPartida:
		i := cat.A22.Identificadores[v]
		quiere := "G"
		donde, otro := "pedimento (registro 507)", "partida (registro 554)"
		if c.Cat == cat.CatIdentPartida {
			quiere = "P"
			donde, otro = otro, donde
		}
		if i.Niveles != "" && !strings.Contains(i.Niveles, quiere) {
			val.enCampo(l, num, NivelError, FuenteAnexo22, "El identificador %s se declara a nivel %s, no a nivel %s.", v, otro, donde)
		}
	case cat.CatContribucion:
		x := cat.A22.Contribuciones[cat.Normaliza(v)]
		quiere, donde := "G", "pedimento"
		if l.def.Partida {
			quiere, donde = "P", "partida"
		}
		if !strings.Contains(x.Nivel, quiere) {
			otro := "partida (registros 556 y 557)"
			if quiere == "P" {
				otro = "pedimento (registros 509 y 510)"
			}
			val.enCampo(l, num, NivelError, FuenteAnexo22, "La contribución %s (%s) es de nivel %s según el Apéndice 12; aquí está a nivel %s.", v, x.Abreviatura, otro, donde)
		}
	}
}

var nombreCatalogo = map[cat.Clave]string{
	cat.CatAduanas: "aduana-sección", cat.CatClaves: "claves de pedimento", cat.CatMedios: "medios de transporte",
	cat.CatPaises: "países, clave M3 de tres letras", cat.CatMonedas: "monedas", cat.CatUnidades: "unidades de medida",
	cat.CatIdentPed: "identificadores", cat.CatIdentPartida: "identificadores", cat.CatContenedores: "tipos de contenedor",
	cat.CatMetodos: "métodos de valoración", cat.CatContribucion: "contribuciones", cat.CatFormasPago: "formas de pago",
	cat.CatTerminos: "términos de facturación", cat.CatDestinos: "destinos de la mercancía", cat.CatTiposTasa: "tipos de tasa",
}

func noASCII(s string) int {
	for i, r := range []rune(s) {
		if r > 126 || (r < 32 && r != '\t') {
			return i
		}
	}
	return -1
}

func partesDecimal(v string) (ent, decs string, ok bool) {
	ent, decs, _ = strings.Cut(v, ".")
	if ent == "" || !soloDigitos(ent) || (strings.Contains(v, ".") && !soloDigitos(decs)) {
		return "", "", false
	}
	return ent, decs, true
}

// fecha interpreta DDMMAAAA.
func fecha(v string) (time.Time, bool) {
	if len(v) != 8 || !soloDigitos(v) {
		return time.Time{}, false
	}
	t, err := time.Parse("02012006", v)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// numero convierte un campo numérico o decimal; ok es falso si no se puede leer.
func numero(v string) (float64, bool) {
	var x float64
	if _, _, ok := partesDecimal(v); !ok {
		return 0, false
	}
	_, err := fmt.Sscan(v, &x)
	return x, err == nil
}

func entero(v string) int64 {
	x, _ := numero(v)
	return int64(x + 0.5)
}
