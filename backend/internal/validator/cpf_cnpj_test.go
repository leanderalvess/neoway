package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateCPF(t *testing.T) {
	tests := []struct {
		name     string
		cpf      string
		expected bool
	}{
		{"CPF válido sem formatação", "11144477735", true},
		{"CPF válido com formatação", "111.444.777-35", true},
		{"CPF inválido - dígito verificador errado", "11144477734", false},
		{"CPF inválido - todos dígitos iguais", "11111111111", false},
		{"CPF inválido - tamanho incorreto", "111444777", false},
		{"CPF inválido - vazio", "", false},
		{"CPF válido - exemplo 2", "52998224725", true},
		{"CPF válido formatado - exemplo 2", "529.982.247-25", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateCPF(tt.cpf)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidateCNPJ(t *testing.T) {
	tests := []struct {
		name     string
		cnpj     string
		expected bool
	}{
		{"CNPJ válido sem formatação", "11222333000181", true},
		{"CNPJ válido com formatação", "11.222.333/0001-81", true},
		{"CNPJ inválido - dígito verificador errado", "11222333000180", false},
		{"CNPJ inválido - todos dígitos iguais", "11111111111111", false},
		{"CNPJ inválido - tamanho incorreto", "112223330001", false},
		{"CNPJ inválido - vazio", "", false},
		{"CNPJ válido - exemplo 2", "34028316000103", true},
		{"CNPJ válido formatado - exemplo 2", "34.028.316/0001-03", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateCNPJ(tt.cnpj)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidateDocument(t *testing.T) {
	tests := []struct {
		name     string
		document string
		expected bool
	}{
		{"CPF válido", "11144477735", true},
		{"CNPJ válido", "11222333000181", true},
		{"CPF formatado válido", "111.444.777-35", true},
		{"CNPJ formatado válido", "11.222.333/0001-81", true},
		{"Documento inválido - tamanho incorreto", "123456", false},
		{"CPF inválido", "11144477734", false},
		{"CNPJ inválido", "11222333000180", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateDocument(tt.document)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatDocument(t *testing.T) {
	tests := []struct {
		name     string
		document string
		expected string
	}{
		{"CPF sem formatação", "11144477735", "111.444.777-35"},
		{"CPF já formatado", "111.444.777-35", "111.444.777-35"},
		{"CNPJ sem formatação", "11222333000181", "11.222.333/0001-81"},
		{"CNPJ já formatado", "11.222.333/0001-81", "11.222.333/0001-81"},
		{"Documento inválido", "123", "123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatDocument(tt.document)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRemoveNonDigits(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"CPF formatado", "111.444.777-35", "11144477735"},
		{"CNPJ formatado", "11.222.333/0001-81", "11222333000181"},
		{"Apenas números", "12345", "12345"},
		{"Com letras", "abc123def456", "123456"},
		{"String vazia", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := removeNonDigits(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAllDigitsEqual(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"Todos iguais", "1111111111", true},
		{"Diferentes", "1234567890", false},
		{"String vazia", "", false},
		{"Um dígito", "5", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := allDigitsEqual(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
