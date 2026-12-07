package masker

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"sync/atomic"
)

var (
	firstNames = []string{
		"Ana", "Bruno", "Camila", "Daniel", "Eduarda", "Felipe", "Gabriela",
		"Henrique", "Isabela", "João", "Larissa", "Lucas", "Mariana", "Mateus",
		"Natália", "Pedro", "Rafael", "Renata", "Thiago", "Vitória",
	}
	lastNames = []string{
		"Almeida", "Barbosa", "Cardoso", "Carvalho", "Costa", "Ferreira",
		"Gomes", "Lima", "Martins", "Melo", "Mendes", "Oliveira", "Pereira",
		"Ribeiro", "Rocha", "Rodrigues", "Santos", "Silva", "Souza", "Teixeira",
	}
	companyPrefixes = []string{
		"Alvorada", "Atlântico", "Aurora", "Bela Vista", "Brasil", "Central",
		"Estrela", "Horizonte", "Litoral", "Meridional", "Nova Era", "Pioneira",
		"Planalto", "Progresso", "Serrana", "Sul", "União", "Vale Verde",
	}
	companySectors = []string{
		"Alimentos", "Comércio", "Consultoria", "Engenharia", "Indústria",
		"Logística", "Serviços", "Sistemas", "Soluções", "Tecnologia",
	}
	companySuffixes = []string{"Ltda", "S.A.", "ME", "EPP"}

	emailSeq atomic.Uint64
)

// GenerateName gera um nome brasileiro plausível.
func GenerateName() string {
	first := firstNames[rand.IntN(len(firstNames))]
	last := lastNames[rand.IntN(len(lastNames))]
	return first + " " + last
}

// GenerateCompany gera uma razão social brasileira plausível.
func GenerateCompany() string {
	prefix := companyPrefixes[rand.IntN(len(companyPrefixes))]
	sector := companySectors[rand.IntN(len(companySectors))]
	suffix := companySuffixes[rand.IntN(len(companySuffixes))]
	return fmt.Sprintf("%s %s %s", prefix, sector, suffix)
}

// GenerateEmail gera um e-mail fictício único no domínio seguro @example.com.
func GenerateEmail() string {
	first := toASCIIEmailPart(firstNames[rand.IntN(len(firstNames))])
	last := toASCIIEmailPart(lastNames[rand.IntN(len(lastNames))])
	seq := emailSeq.Add(1)
	suffix := rand.IntN(900) + 100
	return fmt.Sprintf("%s.%s.%d%d@example.com", first, last, seq, suffix)
}

func toASCIIEmailPart(s string) string {
	r := strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a",
		"é", "e", "ê", "e",
		"í", "i",
		"ó", "o", "ô", "o", "õ", "o",
		"ú", "u",
		"ç", "c",
		" ", "",
	)
	return r.Replace(strings.ToLower(s))
}

// GenerateCPF gera um CPF matematicamente válido (dígitos verificadores módulo 11).
func GenerateCPF(formatted bool) string {
	var d [11]int
	for {
		allEqual := true
		for i := 0; i < 9; i++ {
			d[i] = rand.IntN(10)
			if i > 0 && d[i] != d[0] {
				allEqual = false
			}
		}
		if !allEqual {
			break
		}
	}

	d[9] = cpfCheckDigit(d[:9], 10)
	d[10] = cpfCheckDigit(d[:10], 11)

	if formatted {
		return fmt.Sprintf("%d%d%d.%d%d%d.%d%d%d-%d%d",
			d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7], d[8], d[9], d[10])
	}
	return fmt.Sprintf("%d%d%d%d%d%d%d%d%d%d%d",
		d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7], d[8], d[9], d[10])
}

func cpfCheckDigit(digits []int, startWeight int) int {
	sum := 0
	for i, v := range digits {
		sum += v * (startWeight - i)
	}
	rem := sum % 11
	if rem < 2 {
		return 0
	}
	return 11 - rem
}

// IsValidCPF verifica se uma string (com ou sem pontuação) é um CPF válido.
func IsValidCPF(cpf string) bool {
	digits := extractDigits(cpf)
	if len(digits) != 11 {
		return false
	}
	allEqual := true
	for i := 1; i < 11; i++ {
		if digits[i] != digits[0] {
			allEqual = false
			break
		}
	}
	if allEqual {
		return false
	}
	return digits[9] == cpfCheckDigit(digits[:9], 10) &&
		digits[10] == cpfCheckDigit(digits[:10], 11)
}

var (
	cnpjWeights1 = [12]int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	cnpjWeights2 = [13]int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
)

// GenerateCNPJ gera um CNPJ matematicamente válido (dígitos verificadores módulo 11).
func GenerateCNPJ(formatted bool) string {
	var d [14]int
	for {
		allEqual := true
		for i := 0; i < 8; i++ {
			d[i] = rand.IntN(10)
			if i > 0 && d[i] != d[0] {
				allEqual = false
			}
		}
		if !allEqual {
			break
		}
	}
	// Filial padrão 0001
	d[8], d[9], d[10], d[11] = 0, 0, 0, 1

	d[12] = cnpjCheckDigit(d[:12], cnpjWeights1[:])
	d[13] = cnpjCheckDigit(d[:13], cnpjWeights2[:])

	if formatted {
		return fmt.Sprintf("%d%d.%d%d%d.%d%d%d/%d%d%d%d-%d%d",
			d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7],
			d[8], d[9], d[10], d[11], d[12], d[13])
	}
	return fmt.Sprintf("%d%d%d%d%d%d%d%d%d%d%d%d%d%d",
		d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7],
		d[8], d[9], d[10], d[11], d[12], d[13])
}

func cnpjCheckDigit(digits []int, weights []int) int {
	sum := 0
	for i, w := range weights {
		sum += digits[i] * w
	}
	rem := sum % 11
	if rem < 2 {
		return 0
	}
	return 11 - rem
}

// IsValidCNPJ verifica se uma string (com ou sem pontuação) é um CNPJ válido.
func IsValidCNPJ(cnpj string) bool {
	digits := extractDigits(cnpj)
	if len(digits) != 14 {
		return false
	}
	allEqual := true
	for i := 1; i < 14; i++ {
		if digits[i] != digits[0] {
			allEqual = false
			break
		}
	}
	if allEqual {
		return false
	}
	return digits[12] == cnpjCheckDigit(digits[:12], cnpjWeights1[:]) &&
		digits[13] == cnpjCheckDigit(digits[:13], cnpjWeights2[:])
}

func extractDigits(s string) []int {
	digits := make([]int, 0, len(s))
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits = append(digits, int(r-'0'))
		}
	}
	return digits
}
