package motor

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	cat "github.com/ChristianIvanDev/glosa/motor/catalogo"
)

var (
	// RFC: tres letras (moral) o cuatro (física), fecha AAMMDD y homoclave de tres.
	reRFC = regexp.MustCompile(`^[A-Z&]{3,4}[0-9]{6}[A-Z0-9]{3}$`)
	// CURP: cuatro letras, fecha, sexo, entidad, tres consonantes, diferenciador y dígito.
	reCURP = regexp.MustCompile(`^[A-Z]{4}[0-9]{6}[HMX][A-Z]{2}[A-Z]{3}[A-Z0-9][0-9]$`)
	// Nombre del archivo: mppppnnn.ddd
	reArchivo = regexp.MustCompile(`^m([0-9]{4})([0-9]{3})\.([0-9]{3})$`)
)

// Claves de la industria automotriz que declaran el peso bruto en cero.
var pesoEnCero = []string{"F2", "E1", "E2", "F3", "H1", "I1"}

func (val *validador) relaciones(p *pedimentoEnCurso) {
	inicio := p.lineas[0]
	err := func(l *linea, campo int, fuente, formato string, args ...any) {
		val.enCampo(l, campo, NivelError, fuente, formato, args...)
	}
	aviso := func(l *linea, campo int, fuente, formato string, args ...any) {
		val.enCampo(l, campo, NivelAviso, fuente, formato, args...)
	}
	mov := inicio.v(2)
	// Acuse: solo en eliminación, desistimiento y confirmación de pago.
	if contiene([]string{"2", "3", "8"}, mov) {
		if inicio.v(6) == "" {
			err(inicio, 6, FuenteLineamientos, "En una %s se declara el acuse electrónico de validación del pedimento original.", strings.ToLower(Movimientos[mov]))
		}
	} else if inicio.v(6) != "" {
		err(inicio, 6, FuenteLineamientos, "El acuse electrónico solo se declara en eliminaciones, desistimientos y confirmaciones de pago; aquí va vacío.")
	}
	// El mismo número de pedimento en todos los registros.
	for _, l := range p.lineas[1:] {
		if l.def == nil || l.def.CampoPedimento == 0 {
			continue
		}
		if v := l.v(l.def.CampoPedimento); v != "" && v != p.numero {
			err(l, l.def.CampoPedimento, FuenteLineamientos, "Debe ser el mismo número de pedimento del registro 500 (%s).", p.numero)
		}
	}
	gen := p.primero("501")
	if gen != nil {
		if gen.v(2) != inicio.v(3) {
			err(gen, 2, FuenteLineamientos, "Debe ser la misma patente del campo 3 del registro 500 (%s).", inicio.v(3))
		}
		if gen.v(4) != inicio.v(5) {
			err(gen, 4, FuenteLineamientos, "Debe ser la misma aduana-sección del campo 5 del registro 500 (%s).", inicio.v(5))
		}
		val.datosGenerales(p, gen)
	}
	val.partidas(p, gen)
	val.unicos(p)
	// El primer dígito del pedimento es el último del año; se compara con la fecha de pago declarada.
	for _, l := range p.todos("506") {
		if l.v(3) != "2" {
			continue
		}
		if t, ok := fecha(l.v(4)); ok && len(p.numero) == 7 {
			if anio := strconv.Itoa(t.Year()); p.numero[0] != anio[len(anio)-1] {
				aviso(inicio, 4, FuenteLineamientos, "El primer dígito del pedimento es el último dígito del año en curso; la fecha de pago declarada es de %d.", t.Year())
			}
		}
	}
	// Tasas que no tienen su contribución
	for _, t := range p.todos("509") {
		hay := false
		for _, c := range p.todos("510") {
			if cat.Normaliza(c.v(3)) == cat.Normaliza(t.v(3)) {
				hay = true
			}
		}
		if !hay {
			aviso(t, 3, FuenteGlosa, "Hay tasa para la contribución %s, pero ningún registro 510 con su importe.", t.v(3))
		}
	}
}

func (val *validador) datosGenerales(p *pedimentoEnCurso, gen *linea) {
	err := func(campo int, fuente, formato string, args ...any) {
		val.enCampo(gen, campo, NivelError, fuente, formato, args...)
	}
	aviso := func(campo int, fuente, formato string, args ...any) {
		val.enCampo(gen, campo, NivelAviso, fuente, formato, args...)
	}
	operacion, clave := gen.v(5), gen.v(6)
	if gen.v(8) == "" && gen.v(9) == "" {
		err(9, FuenteLineamientos, "Declara el RFC del importador o exportador (o su CURP si es persona física sin RFC).")
	}
	for _, c := range []int{8, 10} {
		if v := gen.v(c); v != "" && !reCURP.MatchString(v) {
			err(c, FuenteGlosa, "No tiene la forma de una CURP: cuatro letras, la fecha AAMMDD, H, M o X, la entidad, tres consonantes y dos caracteres finales.")
		}
	}
	for _, c := range []int{9, 30} {
		if v := gen.v(c); v != "" && !reRFC.MatchString(v) {
			err(c, FuenteGlosa, "No tiene la forma de un RFC: tres letras (persona moral) o cuatro (física), la fecha AAMMDD y la homoclave de tres caracteres.")
		}
	}
	if operacion == "2" {
		for c := 12; c <= 15; c++ {
			if entero(gen.v(c)) > 0 {
				aviso(c, FuenteLineamientos, "Este campo solo se declara en la importación y el pedimento es de exportación.")
			}
		}
	}
	if operacion == "1" && clave != "CT" {
		for c := 31; c <= 35; c++ {
			if gen.v(c) == "" {
				aviso(c, FuenteLineamientos, "En la importación los decrementables se declaran; si no hay, van en 0.")
			}
		}
	}
	if clave != "CT" {
		peso := gen.v(17)
		if contiene(pesoEnCero, clave) {
			if x, _ := numero(peso); peso != "" && x != 0 {
				aviso(17, FuenteLineamientos, "Con la clave %s de la industria automotriz el peso bruto se declara en cero.", clave)
			}
		} else if x, ok := numero(peso); peso == "" || (ok && x == 0) {
			err(17, FuenteLineamientos, "El peso bruto no puede ir vacío ni en cero.")
		}
		if gen.v(29) == "" {
			err(29, FuenteLineamientos, "Declara el país del domicilio del importador o exportador (Apéndice 4).")
		}
	}
	// Transporte: se exige en importación carretera, ferroviaria y marítima.
	medio := cat.Normaliza(gen.v(20))
	if operacion == "1" && contiene([]string{"1", "6", "7"}, medio) && len(p.todos("502")) == 0 {
		aviso(20, FuenteLineamientos, "En importación por transporte %s se declara el registro 502 (transporte), salvo en consolidados o sin presentación física de la mercancía.", strings.ToLower(cat.A22.MediosTransporte[medio]))
	}
	// CFDI: obligatorio en importación y exportación, con varias excepciones.
	if len(p.todos("505")) == 0 && !contiene([]string{"T1", "L1", "BB", "D1", "K1", "A3", "H1", "H8", "BM", "BO", "CT", "GC"}, clave) {
		aviso(6, FuenteLineamientos, "No hay registro 505 (CFDI o documento equivalente). Es obligatorio en importación y exportación, salvo excepciones (temporales, valor menor a 300 dólares, IMMEX, entre otras).")
	}
	for _, t := range p.todos("502") {
		if v := t.v(3); v != "" && !reRFC.MatchString(v) {
			val.enCampo(t, 3, NivelError, FuenteGlosa, "No tiene la forma de un RFC.")
		}
		if v := t.v(4); v != "" && !reCURP.MatchString(v) {
			val.enCampo(t, 4, NivelError, FuenteGlosa, "No tiene la forma de una CURP.")
		}
	}
}

// partidas revisa la numeración, que cada registro de partida apunte a su 551 y los importes.
func (val *validador) partidas(p *pedimentoEnCurso, gen *linea) {
	operacion, tc := "", 0.0
	if gen != nil {
		operacion = gen.v(5)
		tc, _ = numero(gen.v(11))
	}
	fracciones := map[string]string{}
	esperada := int64(1)
	actual := ""
	tasas := map[string]*linea{}
	pagos := map[string]bool{}
	for _, l := range p.lineas {
		if l.def == nil || !l.def.Partida {
			continue
		}
		num := l.v(4)
		if l.clave == "551" {
			if _, repetida := fracciones[num]; repetida {
				val.enCampo(l, 4, NivelError, FuenteLineamientos, "La partida %s ya existe: el número es único por pedimento.", num)
			} else if soloDigitos(num) {
				if x, _ := strconv.ParseInt(num, 10, 64); x != esperada {
					val.enCampo(l, 4, NivelError, FuenteLineamientos, "Las partidas van consecutivas: se esperaba la %d.", esperada)
				}
				esperada++
			}
			fracciones[num] = l.v(3)
			actual = num
			val.importes(l, operacion, tc)
			if fr := l.v(3); fr != "" && !(len(fr) == 8 && soloDigitos(fr)) {
				val.enCampo(l, 3, NivelError, FuenteGlosa, "La fracción arancelaria de la TIGIE tiene ocho dígitos.")
			}
			continue
		}
		fr, existe := fracciones[num]
		switch {
		case !existe:
			val.enCampo(l, 4, NivelError, FuenteLineamientos, "No hay un registro 551 con la partida %s antes de este renglón.", num)
			continue
		case num != actual:
			val.enCampo(l, 4, NivelAviso, FuenteLineamientos, "Este registro es de la partida %s, pero aparece después de la partida %s: cada partida lleva sus registros justo después de su 551.", num, actual)
		}
		if l.v(3) != fr {
			val.enCampo(l, 3, NivelError, FuenteLineamientos, "Debe ser la misma fracción del registro 551 de la partida %s (%s).", num, fr)
		}
		switch l.clave {
		case "556":
			tasas[num+"|"+cat.Normaliza(l.v(5))] = l
		case "557":
			pagos[num+"|"+cat.Normaliza(l.v(5))] = true
		}
	}
	for k, l := range tasas {
		if !pagos[k] {
			val.enCampo(l, 5, NivelError, FuenteLineamientos, "Cada registro 556 lleva al menos un 557 de la misma contribución, y la partida %s no tiene el 557 de la contribución %s.", l.v(4), l.v(5))
		}
	}
}

func (val *validador) importes(l *linea, operacion string, tc float64) {
	valorAduana := l.v(8)
	switch operacion {
	case "1":
		if valorAduana != "" && entero(valorAduana) == 0 {
			val.enCampo(l, 8, NivelError, FuenteLineamientos, "En la importación el valor en aduana no puede ir en cero.")
		}
	case "2":
		if entero(valorAduana) != 0 {
			val.enCampo(l, 8, NivelError, FuenteLineamientos, "En la exportación el valor en aduana se declara en cero.")
		}
	}
	precio, ok1 := numero(l.v(9))
	dolares, ok2 := numero(l.v(10))
	if ok1 && ok2 && tc > 0 && l.v(9) != "" && l.v(10) != "" {
		equivalente := dolares * tc
		if math.Abs(precio-equivalente) > 1 {
			val.enCampo(l, 9, NivelError, FuenteLineamientos, "No coincide con el valor en dólares: %s USD × %s da %s, y la diferencia no puede ser mayor de un peso.",
				l.v(10), strconv.FormatFloat(tc, 'f', -1, 64), pesos(int64(math.Round(equivalente))))
		}
	}
	if fr := l.v(3); fr != "98010001" && fr != "98040001" && l.v(9) != "" && entero(l.v(9)) == 0 {
		val.enCampo(l, 9, NivelError, FuenteLineamientos, "El precio pagado solo puede ir en cero en las fracciones 98010001 y 98040001 o en ciertas operaciones I1.")
	}
	// Unidades que no se dividen: pieza, cabeza, par, juego.
	for _, par := range [][2]int{{11, 12}, {13, 14}} {
		if contiene([]string{"6", "7", "9", "12"}, cat.Normaliza(l.v(par[1]))) && strings.Contains(strings.TrimRight(l.v(par[0]), "0"), ".") && !strings.HasSuffix(strings.TrimRight(l.v(par[0]), "0"), ".") {
			val.enCampo(l, par[0], NivelError, FuenteLineamientos, "La cantidad no puede tener decimales con la unidad %s.", strings.ToLower(cat.A22.Unidades[cat.Normaliza(l.v(par[1]))]))
		}
	}
}

// unicos revisa las claves que no se pueden repetir dentro del pedimento.
func (val *validador) unicos(p *pedimentoEnCurso) {
	reglas := []struct {
		clave  string
		campos []int
		texto  string
	}{
		{"510", []int{3, 4}, "Ya hay un 510 con la misma contribución y forma de pago: es único por contribución y forma de pago."},
		{"557", []int{4, 5, 6}, "Ya hay un 557 de esta partida con la misma contribución y forma de pago: es único por contribución y forma de pago."},
		{"511", []int{3}, "La secuencia de observaciones no se repite en el pedimento."},
		{"558", []int{4, 5}, "La secuencia de observaciones no se repite en la partida."},
	}
	for _, r := range reglas {
		vistos := map[string]bool{}
		for _, l := range p.todos(r.clave) {
			partes := make([]string, len(r.campos))
			for i, c := range r.campos {
				partes[i] = cat.Normaliza(l.v(c))
			}
			k := strings.Join(partes, "|")
			if vistos[k] {
				val.enCampo(l, r.campos[len(r.campos)-1], NivelError, FuenteLineamientos, "%s", r.texto)
			}
			vistos[k] = true
		}
	}
}

// finDeArchivo revisa el registro 801 y los pedimentos repetidos.
func (val *validador) finDeArchivo(nombre string) {
	vistos := map[string]int{}
	for _, p := range val.peds {
		i := p.lineas[0]
		k := i.v(3) + "|" + i.v(5) + "|" + p.numero
		if antes, ok := vistos[k]; ok {
			val.enCampo(i, 4, NivelError, FuenteLineamientos, "El pedimento %s ya está en la línea %d: no puede haber pedimentos duplicados por aduana y patente.", p.numero, antes)
		}
		vistos[k] = i.num
	}
	var fin *linea
	for _, l := range val.lineas {
		if l.clave == "801" {
			fin = l
			break
		}
	}
	if fin == nil {
		return
	}
	archivo := fin.v(2)
	if m := reArchivo.FindStringSubmatch(archivo); archivo != "" && m == nil {
		val.enCampo(fin, 2, NivelError, FuenteLineamientos, "El nombre del archivo tiene la forma mppppnnn.ddd: «m», la patente, el consecutivo del día y el día juliano.")
	} else if m != nil {
		if m[2] == "000" {
			val.enCampo(fin, 2, NivelError, FuenteLineamientos, "El consecutivo del archivo va del 001 al 999.")
		}
		if d, _ := strconv.Atoi(m[3]); d < 1 || d > 366 {
			val.enCampo(fin, 2, NivelError, FuenteLineamientos, "El día juliano va del 001 al 366.")
		}
		for _, p := range val.peds {
			if pat := p.lineas[0].v(3); pat != "" && pat != m[1] {
				val.enCampo(fin, 2, NivelAviso, FuenteGlosa, "El nombre del archivo lleva la patente %s y el pedimento %s es de la patente %s.", m[1], p.numero, pat)
				break
			}
		}
		if nombre != "" && !strings.EqualFold(nombre, archivo) {
			val.enCampo(fin, 2, NivelAviso, FuenteGlosa, "El archivo se llama «%s» y el registro 801 dice «%s»: el nombre es irrepetible y debe coincidir.", nombre, archivo)
		}
	}
	if v := fin.v(3); soloDigitos(v) {
		if x, _ := strconv.Atoi(v); x != len(val.peds) {
			val.enCampo(fin, 3, NivelError, FuenteLineamientos, "Dice %d pedimentos y el archivo trae %d.", x, len(val.peds))
		}
	}
	if v := fin.v(4); soloDigitos(v) {
		total := 0
		for _, l := range val.lineas {
			if l.clave != "" {
				total++
			}
		}
		// Los lineamientos no aclaran si el 801 se cuenta: se aceptan las dos cuentas.
		if x, _ := strconv.Atoi(v); x != total && x != total-1 {
			val.enCampo(fin, 4, NivelError, FuenteLineamientos, "Dice %d registros y el archivo trae %d (%d sin contar el 801).", x, total, total-1)
		}
	}
}

// pesos da formato a un importe: 1234567 → $1,234,567.
func pesos(x int64) string {
	s := strconv.FormatInt(x, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-$" + b.String()
	}
	return "$" + b.String()
}
