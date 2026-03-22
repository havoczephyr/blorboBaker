<template>
  <div class="modal-backdrop" @click.self="$emit('close')">
    <div class="modal modal-danger">
      <h2 class="modal-title">Permanently Delete Recipe?</h2>
      <p class="modal-body">
        "<strong>{{ title }}</strong>" will be <strong>permanently destroyed</strong>.
        This cannot be undone — the recipe and all its ingredients will be gone forever.
      </p>
      <label class="checkbox-label">
        <input type="checkbox" v-model="confirmed" />
        I understand this recipe will be permanently destroyed
      </label>
      <div class="modal-actions">
        <button class="btn btn-secondary" @click="$emit('close')">Cancel</button>
        <button class="btn btn-danger" :disabled="!confirmed" @click="$emit('confirm')">
          Permanently Delete
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
defineProps({ title: { type: String, required: true } })
defineEmits(['confirm', 'close'])
const confirmed = ref(false)
</script>
