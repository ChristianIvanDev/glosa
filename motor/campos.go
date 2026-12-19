package motor

import cat "github.com/ChristianIvanDev/glosa/motor/catalogo"

// Tipo de dato de un campo, como lo nombran los lineamientos.
type Tipo int

const (
	Numerico Tipo = iota
	Alfanumerico
	Decimal
	Fecha // DDMMAAAA
)

// Declaracion: si el campo se tiene que llenar.
type Declaracion int

const (
	Obligatoria Declaracion = iota
	Condicional
	Opcional
	UsoFuturo // se declara vacío
)

// Campo describe un campo de un registro.
type Campo struct {
	Nombre string
	Tipo   Tipo
	Long   int // longitud máxima (o exacta si Exacta)
	Ent    int // decimales: dígitos enteros
	Dec    int // decimales: dígitos decimales
	Exacta bool
	Decl   Declaracion
	// NoCero: «No podrá declararse en CERO».
	NoCero bool
	Cat    cat.Clave
	// Valores permitidos cuando la lista está en los propios lineamientos.
	Valores []string
	// SinEspeciales: no se permiten ‘ “ ´ * - _ (los acentos ya los rechaza el formato ASCII).
	SinEspeciales bool
}

// Registro es la definición de un tipo de registro del archivo de validación.
type Registro struct {
	Clave  string
	Nombre string
	Campos []Campo // el campo 1 (clave del registro) va en Campos[0]
	// CampoPedimento: número del campo con el número de pedimento (0 si no lleva).
	CampoPedimento int
	// Partida: el registro pertenece a una partida (campos 3 fracción y 4 número de partida).
	Partida bool
}

func n(nombre string, long int, d Declaracion) Campo {
	return Campo{Nombre: nombre, Tipo: Numerico, Long: long, Decl: d}
}
func a(nombre string, long int, d Declaracion) Campo {
	return Campo{Nombre: nombre, Tipo: Alfanumerico, Long: long, Decl: d}
}
func dec(nombre string, ent, decs int, d Declaracion) Campo {
	return Campo{Nombre: nombre, Tipo: Decimal, Long: ent + decs, Ent: ent, Dec: decs, Decl: d}
}
func f(nombre string, d Declaracion) Campo {
	return Campo{Nombre: nombre, Tipo: Fecha, Long: 8, Exacta: true, Decl: d}
}
func (c Campo) exacta() Campo         { c.Exacta = true; return c }
func (c Campo) sinCero() Campo        { c.NoCero = true; return c }
func (c Campo) de(k cat.Clave) Campo  { c.Cat = k; return c }
func (c Campo) uno(v ...string) Campo { c.Valores = v; return c }
func (c Campo) limpio() Campo         { c.SinEspeciales = true; return c }

var (
	tipoReg   = n("Clave del tipo de registro", 3, Obligatoria).exacta()
	pedimento = n("Número de pedimento", 7, Obligatoria).exacta().sinCero()
	fraccion  = a("Fracción arancelaria", 8, Obligatoria).sinCero()
	partida   = n("Número de partida", 5, Obligatoria).sinCero()
)

// Registros revisados campo por campo, según los Lineamientos Técnicos de Registros VOCE-SAAI M3 v9.0.
var Registros = map[string]*Registro{
	"500": {Clave: "500", Nombre: "Inicio de pedimento", Campos: []Campo{
		tipoReg,
		n("Tipo de movimiento", 2, Obligatoria).uno("1", "2", "3", "5", "6", "7", "8", "9"),
		n("Patente o autorización", 4, Obligatoria).exacta().sinCero(),
		pedimento,
		a("Aduana-sección de despacho", 3, Obligatoria).exacta().de(cat.CatAduanas),
		a("Acuse electrónico de validación", 8, Condicional).exacta(),
	}},
	"501": {Clave: "501", Nombre: "Datos generales", Campos: []Campo{
		tipoReg,
		n("Patente o autorización", 4, Obligatoria).exacta().sinCero(),
		pedimento,
		a("Aduana-sección de despacho", 3, Obligatoria).exacta().de(cat.CatAduanas),
		n("Tipo de operación", 1, Obligatoria).uno("1", "2"),
		a("Clave de pedimento", 2, Obligatoria).exacta().de(cat.CatClaves),
		a("Aduana-sección de entrada o salida", 3, Obligatoria).exacta().de(cat.CatAduanas),
		a("CURP del importador o exportador", 18, Condicional).exacta(),
		a("RFC del importador o exportador", 13, Condicional),
		a("CURP del agente, apoderado o mandatario", 18, Obligatoria).exacta(),
		dec("Tipo de cambio", 4, 5, Obligatoria).sinCero(),
		n("Fletes", 12, Condicional),
		n("Seguros", 12, Condicional),
		n("Embalajes", 12, Condicional),
		n("Otros incrementables", 12, Condicional),
		a("Uso futuro", 0, UsoFuturo),
		dec("Peso bruto total", 11, 3, Condicional),
		n("Medio de transporte de salida", 2, Opcional).de(cat.CatMedios),
		n("Medio de transporte de arribo", 2, Opcional).de(cat.CatMedios),
		n("Medio de transporte de entrada o salida", 2, Opcional).de(cat.CatMedios),
		n("Origen o destino de la mercancía", 2, Obligatoria).sinCero().de(cat.CatDestinos),
		a("Nombre del importador o exportador", 120, Obligatoria).sinCero().limpio(),
		a("Calle", 80, Obligatoria).sinCero(),
		a("Número interior", 10, Opcional),
		a("Número exterior", 10, Obligatoria).sinCero(),
		a("Código postal", 10, Obligatoria).sinCero(),
		a("Municipio o ciudad", 80, Obligatoria).sinCero(),
		a("Entidad federativa", 3, Opcional),
		a("País del importador o exportador", 3, Condicional).exacta().de(cat.CatPaises),
		a("RFC de quien emite el CFDI de los servicios", 13, Condicional),
		n("Decrementables por fletes", 12, Condicional),
		n("Decrementables por seguros", 12, Condicional),
		n("Decrementables por carga", 12, Condicional),
		n("Decrementables por descarga", 12, Condicional),
		n("Otros decrementables", 12, Condicional),
	}, CampoPedimento: 3},
	"502": {Clave: "502", Nombre: "Transporte", Campos: []Campo{
		tipoReg, pedimento,
		a("RFC del transportista", 13, Condicional),
		a("CURP del transportista", 18, Condicional).exacta(),
		a("Nombre del transportista", 120, Condicional),
		a("País del medio de transporte", 3, Condicional).exacta().de(cat.CatPaises),
		a("Identificación del transporte", 30, Condicional).sinCero().limpio(),
		n("Total de bultos", 5, Condicional),
		a("Domicilio fiscal del transportista", 150, Condicional),
	}, CampoPedimento: 2},
	"503": {Clave: "503", Nombre: "Guías", Campos: []Campo{
		tipoReg, pedimento,
		a("Guía, manifiesto o conocimiento de embarque", 20, Obligatoria).sinCero(),
		a("Identificador de guía", 1, Obligatoria).uno("M", "H"),
	}, CampoPedimento: 2},
	"504": {Clave: "504", Nombre: "Contenedores", Campos: []Campo{
		tipoReg, pedimento,
		a("Número de contenedor", 12, Obligatoria).sinCero(),
		n("Tipo de contenedor", 2, Obligatoria).sinCero().de(cat.CatContenedores),
	}, CampoPedimento: 2},
	"505": {Clave: "505", Nombre: "CFDI o documento equivalente", Campos: []Campo{
		tipoReg, pedimento,
		f("Fecha del CFDI", Opcional),
		a("Número del acuse de valor o CFDI", 40, Obligatoria).sinCero(),
		a("Término de facturación", 3, Obligatoria).exacta().de(cat.CatTerminos),
		a("Moneda del CFDI", 3, Opcional).exacta().de(cat.CatMonedas),
		dec("Valor en dólares", 12, 2, Obligatoria),
		dec("Valor en la moneda del CFDI", 12, 2, Condicional),
		a("País del CFDI", 3, Opcional).exacta().de(cat.CatPaises),
		a("Entidad federativa del CFDI", 3, Opcional),
		a("Identificación fiscal del proveedor o comprador", 30, Obligatoria),
		a("Proveedor o comprador", 120, Obligatoria).sinCero(),
		a("Calle", 80, Condicional),
		a("Número interior", 10, Opcional),
		a("Número exterior", 10, Opcional),
		a("Código postal", 10, Opcional),
		a("Municipio o ciudad", 80, Opcional),
	}, CampoPedimento: 2},
	"506": {Clave: "506", Nombre: "Fechas", Campos: []Campo{
		tipoReg, pedimento,
		n("Tipo de fecha", 2, Obligatoria).uno("1", "2", "3", "5", "6", "7"),
		f("Fecha", Obligatoria),
	}, CampoPedimento: 2},
	"507": {Clave: "507", Nombre: "Identificadores", Campos: []Campo{
		tipoReg, pedimento,
		a("Clave del identificador", 2, Obligatoria).exacta().de(cat.CatIdentPed),
		a("Complemento 1", 20, Condicional),
		a("Complemento 2", 30, Condicional),
		a("Complemento 3", 40, Condicional),
	}, CampoPedimento: 2},
	"509": {Clave: "509", Nombre: "Tasas a nivel pedimento", Campos: []Campo{
		tipoReg, pedimento,
		n("Clave de la contribución", 2, Obligatoria).de(cat.CatContribucion),
		dec("Tasa de la contribución", 5, 10, Obligatoria).sinCero(),
		n("Tipo de tasa", 2, Obligatoria).de(cat.CatTiposTasa),
	}, CampoPedimento: 2},
	"510": {Clave: "510", Nombre: "Contribuciones a nivel pedimento", Campos: []Campo{
		tipoReg, pedimento,
		n("Clave de la contribución", 2, Obligatoria).de(cat.CatContribucion),
		n("Forma de pago", 3, Obligatoria).de(cat.CatFormasPago),
		n("Importe", 12, Obligatoria),
	}, CampoPedimento: 2},
	"511": {Clave: "511", Nombre: "Observaciones a nivel pedimento", Campos: []Campo{
		tipoReg, pedimento,
		n("Secuencia", 3, Obligatoria).sinCero(),
		a("Observaciones", 120, Obligatoria),
	}, CampoPedimento: 2},
	"516": {Clave: "516", Nombre: "Candados", Campos: []Campo{
		tipoReg, pedimento,
		a("Identificador del transporte", 17, Obligatoria),
		a("Número de candado o precinto fiscal", 21, Obligatoria),
	}, CampoPedimento: 2},
	"551": {Clave: "551", Nombre: "Partidas", Partida: true, Campos: []Campo{
		tipoReg, pedimento, fraccion, partida,
		a("Subdivisión de la fracción (NICO)", 2, Obligatoria).exacta(),
		a("Descripción de la mercancía", 250, Obligatoria).sinCero(),
		dec("Precio unitario", 10, 5, Condicional),
		n("Valor en aduana", 12, Obligatoria),
		n("Precio pagado o valor comercial", 12, Obligatoria),
		dec("Valor en dólares", 12, 2, Condicional),
		dec("Cantidad en unidad de medida de comercialización", 12, 3, Obligatoria),
		n("Unidad de medida de comercialización", 2, Obligatoria).sinCero().de(cat.CatUnidades),
		dec("Cantidad en unidad de medida de la tarifa", 13, 5, Obligatoria),
		n("Unidad de medida de la tarifa", 2, Obligatoria).sinCero().de(cat.CatUnidades),
		n("Valor agregado", 12, Opcional),
		a("Vinculación", 1, Obligatoria).uno("0", "1", "2"),
		n("Método de valoración", 2, Obligatoria).de(cat.CatMetodos),
		a("Código de producto", 0, UsoFuturo),
		a("Marca", 80, Condicional),
		a("Modelo o lote", 80, Condicional),
		a("País de origen o destino", 3, Obligatoria).exacta().de(cat.CatPaises),
		a("País vendedor o comprador", 3, Obligatoria).exacta().de(cat.CatPaises),
		a("Entidad federativa de origen", 0, UsoFuturo),
		a("Entidad federativa de destino", 0, UsoFuturo),
		a("Entidad federativa del comprador", 0, UsoFuturo),
		a("Entidad federativa del vendedor", 0, UsoFuturo),
	}, CampoPedimento: 2},
	"552": {Clave: "552", Nombre: "Mercancías", Partida: true, Campos: []Campo{
		tipoReg, pedimento, fraccion, partida,
		a("VIN o número de serie", 25, Obligatoria),
		n("Kilometraje del vehículo", 6, Condicional),
	}, CampoPedimento: 2},
	"554": {Clave: "554", Nombre: "Identificadores a nivel partida", Partida: true, Campos: []Campo{
		tipoReg, pedimento, fraccion, partida,
		a("Clave del identificador", 2, Obligatoria).exacta().de(cat.CatIdentPartida),
		a("Complemento 1", 20, Condicional),
		a("Complemento 2", 50, Condicional),
		a("Complemento 3", 40, Condicional),
	}, CampoPedimento: 2},
	"556": {Clave: "556", Nombre: "Tasas a nivel partida", Partida: true, Campos: []Campo{
		tipoReg, pedimento, fraccion, partida,
		n("Clave de la contribución", 2, Obligatoria).de(cat.CatContribucion),
		dec("Tasa", 5, 10, Obligatoria).sinCero(),
		n("Tipo de tasa", 2, Obligatoria).de(cat.CatTiposTasa),
	}, CampoPedimento: 2},
	"557": {Clave: "557", Nombre: "Contribuciones a nivel partida", Partida: true, Campos: []Campo{
		tipoReg, pedimento, fraccion, partida,
		n("Clave de la contribución", 2, Obligatoria).de(cat.CatContribucion),
		n("Forma de pago", 3, Obligatoria).de(cat.CatFormasPago),
		n("Importe", 12, Obligatoria),
	}, CampoPedimento: 2},
	"558": {Clave: "558", Nombre: "Observaciones a nivel partida", Partida: true, Campos: []Campo{
		tipoReg, pedimento, fraccion, partida,
		n("Secuencia", 3, Obligatoria).sinCero(),
		a("Observaciones", 120, Obligatoria).sinCero().limpio(),
	}, CampoPedimento: 2},
	"800": {Clave: "800", Nombre: "Firma electrónica del pedimento", Campos: []Campo{
		tipoReg, pedimento,
		n("Tipo de figura", 1, Obligatoria).uno("1", "2", "3"),
		a("e.firma", 360, Obligatoria).sinCero(),
		a("Número de serie del certificado", 25, Obligatoria).sinCero(),
	}, CampoPedimento: 2},
	"801": {Clave: "801", Nombre: "Fin de archivo", Campos: []Campo{
		tipoReg,
		a("Nombre del archivo", 12, Obligatoria).exacta(),
		n("Cantidad de pedimentos", 5, Obligatoria).sinCero(),
		n("Cantidad de registros", 5, Obligatoria).sinCero(),
		a("Clave del prevalidador", 5, Condicional),
	}},
}

// Reconocidos: existen en los lineamientos pero Glosa no revisa sus campos.
var Reconocidos = map[string]string{
	"301": "Datos generales del pedimento complementario",
	"302": "Prueba suficiente",
	"351": "Determinación de contribuciones por el art. 2.5 del T-MEC",
	"352": "Detalle de importación a EUA/CAN",
	"353": "Determinación y pago de contribuciones por el art. 2.5 del T-MEC",
	"355": "Pago de contribuciones por el art. 2.5 del T-MEC",
	"358": "Observaciones a nivel partida del complementario",
	"508": "Cuentas aduaneras y cuentas aduaneras de garantía",
	"512": "Descargos",
	"513": "Compensaciones",
	"514": "Documentos que amparan las formas de pago virtuales",
	"515": "Informe de la industria automotriz",
	"520": "Destinatario",
	"553": "Permisos",
	"555": "Cuentas aduaneras de garantía a nivel partida",
	"560": "Partidas del informe de la industria automotriz",
	"601": "Datos generales del previo de consolidado",
	"701": "Rectificación",
	"702": "Diferencias de contribuciones",
}

// Orden del pedimento normal según los lineamientos («Estructura del archivo de validación»).
var ordenNormal = []string{
	"500", "501", "502", "516", "503", "504", "520", "505", "506", "507", "508", "509", "510",
	"511", "512", "513", "514", "551", "552", "553", "554", "555", "556", "557", "353", "558", "800",
}

// Movimientos del campo 2 del registro 500.
var Movimientos = map[string]string{
	"1": "Pedimento nuevo", "2": "Eliminación", "3": "Desistimiento", "5": "Informe de la industria automotriz",
	"6": "Pedimento complementario", "7": "Despacho anticipado", "8": "Confirmación de pago", "9": "Global complementario",
}

// TiposFecha del campo 3 del registro 506.
var TiposFecha = map[string]string{
	"1": "Entrada", "2": "Pago", "3": "Extracción", "5": "Presentación", "6": "Importación a EUA/CAN", "7": "Pago del pedimento original",
}

// RegistroInfo es la definición que se muestra en la interfaz: el nombre de cada campo.
type RegistroInfo struct {
	Clave  string   `json:"clave"`
	Nombre string   `json:"nombre"`
	Campos []string `json:"campos"`
}

// Definiciones lista los registros que se revisan campo por campo.
func Definiciones() map[string]RegistroInfo {
	r := map[string]RegistroInfo{}
	for k, d := range Registros {
		info := RegistroInfo{Clave: k, Nombre: d.Nombre}
		for _, c := range d.Campos {
			info.Campos = append(info.Campos, c.Nombre)
		}
		r[k] = info
	}
	for k, nombre := range Reconocidos {
		r[k] = RegistroInfo{Clave: k, Nombre: nombre, Campos: []string{}}
	}
	return r
}
