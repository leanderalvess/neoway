import { ref } from 'vue';

export function useModal<T = any>() {
  const isOpen = ref(false);
  const data = ref<T | null>(null);

  const open = (payload?: T) => {
    isOpen.value = true;
    if (payload !== undefined) {
      data.value = payload;
    }
  };

  const close = () => {
    isOpen.value = false;
    data.value = null;
  };

  return {
    isOpen,
    data,
    open,
    close,
  };
}
