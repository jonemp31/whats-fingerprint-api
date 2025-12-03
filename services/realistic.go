package services

import (
	"fmt"
	"math/rand"
	"time"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// GenerateHardwareConcurrency gera hardware concurrency realista
func GenerateHardwareConcurrency(platform string) int {
	time.Sleep(time.Nanosecond * time.Duration(rand.Intn(1000)))

	if platform == "windows" {
		// Windows: número par entre 2 e 64
		cores := []int{2, 4, 6, 8, 12, 16, 20, 24, 32, 48, 64}
		return cores[rand.Intn(len(cores))]
	}

	// Mobile (Android/iOS): entre 4 e 8
	cores := []int{4, 6, 8}
	return cores[rand.Intn(len(cores))]
}

// GenerateMemory gera memória RAM realista (em MB)
func GenerateMemory(platform string) int {
	time.Sleep(time.Nanosecond * time.Duration(rand.Intn(1000)))

	if platform == "windows" {
		// Windows: número par entre 4GB e 128GB
		memoryGB := []int{4, 6, 8, 12, 16, 24, 32, 48, 64, 96, 128}
		return memoryGB[rand.Intn(len(memoryGB))] * 1024
	}

	// Mobile: entre 4GB e 12GB
	memoryGB := []int{4, 6, 8, 10, 12}
	return memoryGB[rand.Intn(len(memoryGB))] * 1024
}

// GenerateMACAddress gera MAC Address realista
func GenerateMACAddress() string {
	time.Sleep(time.Nanosecond * time.Duration(rand.Intn(1000))) // Prefixos comuns de fabricantes
	prefixes := []string{
		"00-1E-64", "4C-72-B9", "00-50-43", "00-1B-63", "00-23-6C",
		"00-26-BB", "00-0C-29", "08-00-27", "52-54-00", "00-15-5D",
		"00-50-56", "00-05-69", "00-03-FF", "00-0F-EA", "00-14-22",
		"A0-78-17", "B8-27-EB", "DC-A6-32", "E8-DE-27", "F4-F5-D8",
	}

	prefix := prefixes[rand.Intn(len(prefixes))]

	// Gera os 3 últimos octetos aleatórios
	return fmt.Sprintf("%s-%02X-%02X-%02X",
		prefix,
		rand.Intn(256),
		rand.Intn(256),
		rand.Intn(256),
	)
}

// Localizações no Sudeste do Brasil (SP, RJ, MG, PR)
type BrazilLocation struct {
	City      string
	State     string
	StateCode string
	Latitude  float64
	Longitude float64
}

var brazilLocations = []BrazilLocation{
	// São Paulo
	{"São Paulo", "São Paulo", "SP", -23.5505, -46.6333},
	{"Campinas", "São Paulo", "SP", -22.9099, -47.0626},
	{"Santos", "São Paulo", "SP", -23.9608, -46.3334},
	{"São José dos Campos", "São Paulo", "SP", -23.1791, -45.8872},
	{"Ribeirão Preto", "São Paulo", "SP", -21.1704, -47.8103},
	{"Sorocaba", "São Paulo", "SP", -23.5015, -47.4526},
	{"Guarulhos", "São Paulo", "SP", -23.4538, -46.5333},
	{"Osasco", "São Paulo", "SP", -23.5329, -46.7916},
	{"Santo André", "São Paulo", "SP", -23.6636, -46.5341},
	{"São Bernardo do Campo", "São Paulo", "SP", -23.6914, -46.5650},

	// Rio de Janeiro
	{"Rio de Janeiro", "Rio de Janeiro", "RJ", -22.9068, -43.1729},
	{"Niterói", "Rio de Janeiro", "RJ", -22.8833, -43.1036},
	{"Duque de Caxias", "Rio de Janeiro", "RJ", -22.7858, -43.3054},
	{"Nova Iguaçu", "Rio de Janeiro", "RJ", -22.7592, -43.4511},
	{"Petrópolis", "Rio de Janeiro", "RJ", -22.5050, -43.1789},
	{"Volta Redonda", "Rio de Janeiro", "RJ", -22.5231, -44.1042},
	{"Campos dos Goytacazes", "Rio de Janeiro", "RJ", -21.7622, -41.3181},
	{"Cabo Frio", "Rio de Janeiro", "RJ", -22.8788, -42.0186},

	// Minas Gerais
	{"Belo Horizonte", "Minas Gerais", "MG", -19.9167, -43.9345},
	{"Uberlândia", "Minas Gerais", "MG", -18.9186, -48.2772},
	{"Contagem", "Minas Gerais", "MG", -19.9318, -44.0540},
	{"Juiz de Fora", "Minas Gerais", "MG", -21.7642, -43.3502},
	{"Betim", "Minas Gerais", "MG", -19.9678, -44.1983},
	{"Montes Claros", "Minas Gerais", "MG", -16.7289, -43.8619},
	{"Uberaba", "Minas Gerais", "MG", -19.7472, -47.9380},
	{"Governador Valadares", "Minas Gerais", "MG", -18.8511, -41.9495},
	{"Poços de Caldas", "Minas Gerais", "MG", -21.7878, -46.5614},
	{"Sete Lagoas", "Minas Gerais", "MG", -19.4658, -44.2469},

	// Paraná
	{"Curitiba", "Paraná", "PR", -25.4284, -49.2733},
	{"Londrina", "Paraná", "PR", -23.3045, -51.1696},
	{"Maringá", "Paraná", "PR", -23.4205, -51.9331},
	{"Ponta Grossa", "Paraná", "PR", -25.0916, -50.1668},
	{"Cascavel", "Paraná", "PR", -24.9555, -53.4552},
	{"Foz do Iguaçu", "Paraná", "PR", -25.5163, -54.5854},
	{"Paranaguá", "Paraná", "PR", -25.5200, -48.5083},
	{"Guarapuava", "Paraná", "PR", -25.3906, -51.4625},
	{"Toledo", "Paraná", "PR", -24.7136, -53.7429},
}

// GenerateBrazilLocation gera localização aleatória no Sudeste do Brasil
func GenerateBrazilLocation() BrazilLocation {
	time.Sleep(time.Nanosecond * time.Duration(rand.Intn(1000)))
	return brazilLocations[rand.Intn(len(brazilLocations))]
}

// ISPs brasileiros
var brazilISPs = []string{
	"Claro", "Tim", "Vivo", "Algar Telecom", "Claro NET", "Vivo Fibra", "Oi Fibra",
	"Tim Live Fibra", "Brisanet", "Desktop", "Americanet", "Unifique", "Ligga Telecom",
	"Giga Mais Fibra", "Desktop Internet", "Clicknet Internet", "Net Company Telecom",
	"Sky Banda Larga", "EB Fibra", "Alares Telecom", "Starlink Brasil", "MHNET Telecom",
	"Sempre Internet", "Blink Telecom", "BrSuper", "Dtel Telecom", "Valenet", "Copel",
	"BrFibra", "Vivo Empresas", "MARINTER TELECOM", "plugarinternet",
	"Linkup Telecomunicações", "LESTE TELECOM", "UNONET FIBRA",
	"KASATECH PROVEDOR DE INTERNET", "EXPLORERNET", "INTERPLUS FIBRA",
	"Impactusnet Internet", "ESTRELAS INTERNET", "TRÍADE FIBRA", "linkce telecom",
	"EASY NET TELECOMUNICAÇÕES", "FBN TELECOM", "DW SOLUTIONS INTERNET",
	"RL NET Internet", "FIBRATURBO.NET.BR", "DELTA FIBRA", "TOPNET MS",
	"HI-MAX TELECOM", "LINFORTEL INTERNET", "MEGANET TECNOLOGIA", "Omegasul",
	"MULTI CONNECT FIBRA", "G3 GLOBAL TELECOM", "ASERNET INTERNET",
	"MYNET COMUNICAÇÕES", "LinQ Telecom", "Amazônia Telecom", "IW MULTI SOLUÇÕES",
	"Estrelas Informacao", "OLLÁ TELECOM", "ENET MULTI SOLUÇÕES",
	"THE FIBER A INTERNET", "FIBRALINK", "PARANHANANET", "Sem Fronteiras - UltraFibra",
	"VIRTUAL CONNECT", "IBI INTERNET INCRÍVEL", "Wix Telecom Brasil",
	"Júpiter Internet", "Spacy Net", "Internet Way", "Fixtell Nordeste Telecom",
	"AMTECK TELECOM", "REDESIM TELECOM", "wgo", "Agatangelo Telecom",
	"TURBO10 TELECOM", "VAMOS INTERNET", "FASTSIGNAL INTERNET", "Gb Online",
	"MULTI SYSTEM TELECOM", "ZEN TELECOM", "CYBERLINE", "AW Fibra",
	"Wgo Multimidia", "INFINITYGO TELECOM", "Lanfibra", "Link Net Banda Larga",
	"Sol Provedor De Internet", "GLOBOFIBER TELECOM", "Carlessi Internet",
	"LCI Telecom", "Lm Net Telecom", "ATEKY INTERNET", "CONNECT INTERNET SEM LIMITES",
	"Micron Internet", "TOLEDO FIBRA", "MKS CONNECT COMUNICAÇÃO MULT.",
	"Radar Internet", "Internet Ágil", "Virtex Telecom", "EVOTTEL", "Coopera",
	"LÍDER INTERNET", "Smart Net", "Global Conecta", "Hosanna Telecom",
	"Rolim Net", "LIFECONNECTIONS", "R3 INTERNET", "G21 Telecom", "Intlink",
	"Cambuhy Telecom", "Fiber Connect", "RBT Internet", "ENTRE",
	"turbonet-internet-banda-larga", "Montenet", "FIBRA CONECTA", "01NET",
	"Oquei Telecom", "DELTA CONNECT", "SPEEDNET ACARÁ", "Rede ConexãoNet",
	"Novaredenet", "ultranet-network", "GIS INTERNET", "GOX", "Ariki",
	"SPEEDTRAVEL TELECOM", "Asces-Net", "TEONET TELECOMUNICAÇÕES LTDA",
	"EGR NET", "INTERFIBRAS", "Speed Net Tel. Com", "TEL3 TELECOM",
	"PANDA INTERNET FIBRA", "START NET TELECOM", "WINQ ULTRANET",
	"NetFácil ISP Telecom", "AMD Telecom", "Innova", "Seeg Fibras",
	"Etecc Fibra Optica Telecom", "HOUSENET TELECOMUNICAÇÕES", "SOFT SYSTEM TELECOM",
	"MEGALINK TELECOM+", "OPYT", "CNX.net", "Foxconect", "Life.In Telecom",
	"NOVATEC INTERNET", "Planetclick", "Navenet Internet", "Sales Telecom",
	"Bot Internet", "ARCC RIO TELECOM", "Terabyte Telecom B Larga", "MSFIBRA",
	"FIBER SYS INTERNET PREMIUM", "IGP FIBRA", "Flash Net Brasil Telecom",
	"Ragtek Telecom", "UP NET TELECOM", "T & I", "jr-telecomm", "HELP INTERNET",
	"Zum Telecom", "PINHEIRONET", "Aonet Internet", "Mmm G", "ARACAGYTELECOM",
	"gigabyte-internet", "ACB Fibra", "L2K INTERNET", "LIFE", "Conecta",
	"Nova Network", "Dvoranem Fernandes", "Nicnet", "TURBONETWORK", "CLICK FIBRA",
	"GENESYS FIBRA", "Mega Ip Connect", "Brasil Tecpar", "Redemetro Telecom",
	"MUNDIAL TELECOM", "R.R.Comunicacao & Multimidia", "Masterlink Internet",
	"CONNECT INTERNET", "Provale Scm", "WEB LACERDA", "NOSSA NET", "Planetfiber",
	"Brava - Pontes e Lacerda", "Rapid Fibra", "NETCASTER GPN FIBRA", "GL FIBRA",
	"MAGOFY", "Softway Fibra", "Conectnet Telecom", "INTERATIVA TELECOM",
}

// GenerateISP gera ISP aleatório
func GenerateISP() string {
	time.Sleep(time.Nanosecond * time.Duration(rand.Intn(1000)))
	return brazilISPs[rand.Intn(len(brazilISPs))]
}
