<template>
  <div class="modal-backdrop" @click.self="$emit('close')">
    <div class="modal">
      <h2 class="modal-title">Archive Recipe?</h2>
      <p class="modal-body">
        "<strong>{{ title }}</strong>" will be moved to your archive.
        You can restore it any time from the <em>Archived Recipes</em> section.
      </p>
      <div class="modal-actions">
        <button class="btn btn-secondary" @click="$emit('close')">Cancel</button>
        <button class="btn btn-warning" @click="$emit('confirm')">Archive</button>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({ title: { type: String, required: true } })
defineEmits(['confirm', 'close'])
</script>
