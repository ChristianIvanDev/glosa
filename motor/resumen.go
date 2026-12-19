package motor

import (
	"sort"
	"strconv"

	cat "github.com/ChristianIvanDev/glosa/motor/catalogo"
)

// resumen arma los datos que se muestran del pedimento: quién, qué y cuánto paga.
func (p *pedimentoEnCurso) resumen() Pedimento {
	inicio := p.lineas[0]
	r := Pedimento{
		Numero: p.numero, Patente: inicio.v(3), Aduana: inicio.v(5), Movimiento: Movimientos[inicio.v(2)],
		LineaInicio: p.inicio, LineaFin: p.fin, Registros: len(p.lineas),
		Partidas: []Partida{}, Liquidacion: []Importe{}, Fechas: []FechaDeclarada{},
	}
	r.AduanaNombre, _ = cat.A22.Busca(cat.CatAduanas, r.Aduana)
	if g := p.primero("501"); g != nil {
		switch g.v(5) {
		case "1":
			r.Operacion = "Importación"
		case "2":
			r.Operacion = "Exportación"
		}
		r.Clave = g.v(6)
		r.ClaveNombre, _ = cat.A22.Busca(cat.CatClaves, r.Clave)
		r.Importador, r.RFC, r.TipoCambio, r.PesoBruto = g.v(22), g.v(9), g.v(11), g.v(17)
		for c := 12; c <= 15; c++ {
			r.Incrementables += entero(g.v(c))
		}
	}
	for _, l := range p.todos("551") {
		pt := Partida{Numero: l.v(4), Fraccion: l.v(3), Descripcion: l.v(6), ValorAduana: entero(l.v(8)), Precio: entero(l.v(9)), Linea: l.num}
		pt.Dolares, _ = numero(l.v(10))
		r.Partidas = append(r.Partidas, pt)
		r.ValorAduana += pt.ValorAduana
		r.PrecioPagado += pt.Precio
		r.Dolares += pt.Dolares
	}
	type llave struct{ clave, forma, nivel string }
	suma := map[llave]int64{}
	var orden []llave
	agrega := func(k llave, x int64) {
		if _, ok := suma[k]; !ok {
			orden = append(orden, k)
		}
		suma[k] += x
	}
	for _, l := range p.todos("510") {
		agrega(llave{cat.Normaliza(l.v(3)), cat.Normaliza(l.v(4)), "pedimento"}, entero(l.v(5)))
	}
	for _, l := range p.todos("557") {
		agrega(llave{cat.Normaliza(l.v(5)), cat.Normaliza(l.v(6)), "partidas"}, entero(l.v(7)))
	}
	for _, k := range orden {
		c := cat.A22.Contribuciones[k.clave]
		im := Importe{Clave: k.clave, Abreviatura: c.Abreviatura, Nombre: c.Nombre, FormaPago: k.forma, NombrePago: cat.A22.FormasPago[k.forma], Pesos: suma[k], Nivel: k.nivel}
		r.Liquidacion = append(r.Liquidacion, im)
		if k.forma == "0" {
			r.Efectivo += im.Pesos
		}
	}
	sort.SliceStable(r.Liquidacion, func(i, j int) bool {
		a, _ := strconv.Atoi(r.Liquidacion[i].Clave)
		b, _ := strconv.Atoi(r.Liquidacion[j].Clave)
		return a < b
	})
	for _, l := range p.todos("506") {
		if t, ok := fecha(l.v(4)); ok {
			r.Fechas = append(r.Fechas, FechaDeclarada{Tipo: l.v(3), Nombre: TiposFecha[l.v(3)], Fecha: t.Format("2006-01-02")})
		}
	}
	return r
}
