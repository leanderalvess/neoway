<template>
  <Card title="Adicionar CPF/CNPJ">
    <form @submit.prevent="handleSubmit">
      <FormField label="CPF ou CNPJ" id="document-number" :error="error" :success="success" required>
        <BaseInput id="document-number" v-model="documentNumber" type="text"
          placeholder="Digite o CPF (11 dígitos) ou CNPJ (14 dígitos)" :has-error="!!error" :disabled="loading"
          @input="error = ''" />
      </FormField>
      <BaseButton type="submit" variant="primary" :loading="loading" :disabled="loading">
        {{ loading ? 'Adicionando...' : 'Adicionar' }}
      </BaseButton>
    </form>
  </Card>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import Card from '../molecules/Card.vue';
import FormField from '../molecules/FormField.vue';
import BaseInput from '../atoms/BaseInput.vue';
import BaseButton from '../atoms/BaseButton.vue';

interface Emits {
  (e: 'submit', number: string): Promise<void>;
}

const emit = defineEmits<Emits>();

const documentNumber = ref('');
const error = ref('');
const success = ref('');
const loading = ref(false);

const isCpfValid = (cpf: string): boolean => {
  const cleaned = cpf.replace(/\D/g, '');

  if (cleaned.length !== 11) return false;

  // Verifica se todos os dígitos são iguais
  if (/^(\d)\1+$/.test(cleaned)) return false;

  // Validação do primeiro dígito verificador
  let sum = 0;
  for (let i = 0; i < 9; i++) {
    sum += parseInt(cleaned.charAt(i)) * (10 - i);
  }
  let digit = 11 - (sum % 11);
  if (digit >= 10) digit = 0;
  if (digit !== parseInt(cleaned.charAt(9))) return false;

  // Validação do segundo dígito verificador
  sum = 0;
  for (let i = 0; i < 10; i++) {
    sum += parseInt(cleaned.charAt(i)) * (11 - i);
  }
  digit = 11 - (sum % 11);
  if (digit >= 10) digit = 0;
  if (digit !== parseInt(cleaned.charAt(10))) return false;

  return true;
};

const isCnpjValid = (cnpj: string): boolean => {
  const cleaned = cnpj.replace(/\D/g, '');

  if (cleaned.length !== 14) return false;

  // Verifica se todos os dígitos são iguais
  if (/^(\d)\1+$/.test(cleaned)) return false;

  // Validação do primeiro dígito verificador
  let size = cleaned.length - 2;
  let numbers = cleaned.substring(0, size);
  const digits = cleaned.substring(size);
  let sum = 0;
  let pos = size - 7;

  for (let i = size; i >= 1; i--) {
    sum += parseInt(numbers.charAt(size - i)) * pos--;
    if (pos < 2) pos = 9;
  }

  let result = sum % 11 < 2 ? 0 : 11 - (sum % 11);
  if (result !== parseInt(digits.charAt(0))) return false;

  // Validação do segundo dígito verificador
  size = size + 1;
  numbers = cleaned.substring(0, size);
  sum = 0;
  pos = size - 7;

  for (let i = size; i >= 1; i--) {
    sum += parseInt(numbers.charAt(size - i)) * pos--;
    if (pos < 2) pos = 9;
  }

  result = sum % 11 < 2 ? 0 : 11 - (sum % 11);
  if (result !== parseInt(digits.charAt(1))) return false;

  return true;
};

const validateDocument = (value: string): string | null => {
  const cleaned = value.replace(/\D/g, '');

  if (!cleaned) {
    return 'Por favor, digite um CPF ou CNPJ';
  }

  if (cleaned.length === 11) {
    if (!isCpfValid(cleaned)) {
      return 'CPF inválido. Verifique os dígitos informados.';
    }
  } else if (cleaned.length === 14) {
    if (!isCnpjValid(cleaned)) {
      return 'CNPJ inválido. Verifique os dígitos informados.';
    }
  } else {
    return 'Documento deve ter 11 dígitos (CPF) ou 14 dígitos (CNPJ)';
  }

  return null;
};

const handleSubmit = async () => {
  error.value = '';
  success.value = '';

  if (!documentNumber.value.trim()) {
    error.value = 'Por favor, digite um CPF ou CNPJ';
    return;
  }

  // Validação de CPF/CNPJ
  const validationError = validateDocument(documentNumber.value);
  if (validationError) {
    error.value = validationError;
    return;
  }

  try {
    loading.value = true;
    await emit('submit', documentNumber.value);
    success.value = 'Documento adicionado com sucesso!';
    documentNumber.value = '';

    setTimeout(() => {
      success.value = '';
    }, 3000);
  } catch (err: any) {
    error.value = err.response?.data?.error || 'Erro ao adicionar documento';
  } finally {
    loading.value = false;
  }
};
</script>
