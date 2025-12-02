package validator

import (
	"regexp"
	"strconv"
)

// ValidateCPF valida um CPF verificando o dígito verificador
func ValidateCPF(cpf string) bool {
	// Remove caracteres não numéricos
	cpf = removeNonDigits(cpf)

	// CPF deve ter exatamente 11 dígitos
	if len(cpf) != 11 {
		return false
	}

	// Verifica se todos os dígitos são iguais (CPF inválido)
	if allDigitsEqual(cpf) {
		return false
	}

	// Calcula o primeiro dígito verificador
	sum := 0
	for i := 0; i < 9; i++ {
		digit, _ := strconv.Atoi(string(cpf[i]))
		sum += digit * (10 - i)
	}
	firstDigit := (sum * 10) % 11
	if firstDigit == 10 {
		firstDigit = 0
	}

	// Verifica o primeiro dígito
	if firstDigit != int(cpf[9]-'0') {
		return false
	}

	// Calcula o segundo dígito verificador
	sum = 0
	for i := 0; i < 10; i++ {
		digit, _ := strconv.Atoi(string(cpf[i]))
		sum += digit * (11 - i)
	}
	secondDigit := (sum * 10) % 11
	if secondDigit == 10 {
		secondDigit = 0
	}

	// Verifica o segundo dígito
	return secondDigit == int(cpf[10]-'0')
}

// ValidateCNPJ valida um CNPJ verificando o dígito verificador
func ValidateCNPJ(cnpj string) bool {
	// Remove caracteres não numéricos
	cnpj = removeNonDigits(cnpj)

	// CNPJ deve ter exatamente 14 dígitos
	if len(cnpj) != 14 {
		return false
	}

	// Verifica se todos os dígitos são iguais (CNPJ inválido)
	if allDigitsEqual(cnpj) {
		return false
	}

	// Calcula o primeiro dígito verificador
	weights1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i := 0; i < 12; i++ {
		digit, _ := strconv.Atoi(string(cnpj[i]))
		sum += digit * weights1[i]
	}
	firstDigit := sum % 11
	if firstDigit < 2 {
		firstDigit = 0
	} else {
		firstDigit = 11 - firstDigit
	}

	// Verifica o primeiro dígito
	if firstDigit != int(cnpj[12]-'0') {
		return false
	}

	// Calcula o segundo dígito verificador
	weights2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum = 0
	for i := 0; i < 13; i++ {
		digit, _ := strconv.Atoi(string(cnpj[i]))
		sum += digit * weights2[i]
	}
	secondDigit := sum % 11
	if secondDigit < 2 {
		secondDigit = 0
	} else {
		secondDigit = 11 - secondDigit
	}

	// Verifica o segundo dígito
	return secondDigit == int(cnpj[13]-'0')
}

// ValidateDocument valida CPF ou CNPJ baseado no tamanho
func ValidateDocument(document string) bool {
	clean := removeNonDigits(document)

	switch len(clean) {
	case 11:
		return ValidateCPF(document)
	case 14:
		return ValidateCNPJ(document)
	default:
		return false
	}
}

// removeNonDigits remove todos os caracteres não numéricos
func removeNonDigits(s string) string {
	reg := regexp.MustCompile(`[^0-9]`)
	return reg.ReplaceAllString(s, "")
}

// allDigitsEqual verifica se todos os dígitos são iguais
func allDigitsEqual(s string) bool {
	if len(s) == 0 {
		return false
	}
	first := s[0]
	for i := 1; i < len(s); i++ {
		if s[i] != first {
			return false
		}
	}
	return true
}

// FormatDocument formata o documento para exibição
func FormatDocument(document string) string {
	clean := removeNonDigits(document)

	switch len(clean) {
	case 11:
		// Formato CPF: 000.000.000-00
		return clean[0:3] + "." + clean[3:6] + "." + clean[6:9] + "-" + clean[9:11]
	case 14:
		// Formato CNPJ: 00.000.000/0000-00
		return clean[0:2] + "." + clean[2:5] + "." + clean[5:8] + "/" + clean[8:12] + "-" + clean[12:14]
	default:
		return document
	}
}
