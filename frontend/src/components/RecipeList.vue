<template>
  <aside class="recipe-list">
    <div class="list-header">
      <span class="list-title">Recipes</span>
      <div class="list-header-actions">
        <button class="btn btn-secondary btn-sm" @click="$emit('import')" title="Import .bbaker file">Import</button>
        <button class="btn btn-primary btn-sm" @click="$emit('new')">+ New</button>
      </div>
    </div>

    <!-- Active recipes -->
    <div class="list-section">
      <div
        v-for="r in activeRecipes"
        :key="r.id"
        class="list-item"
        :class="{ selected: r.id === selectedId }"
        @click="$emit('select', r.id)"
      >
        <div class="item-title">{{ r.title || 'Untitled' }}<span v-if="r.hasImage" class="image-dot" title="Has photo"> 📷</span></div>
        <div class="item-date">{{ formatDate(r.updatedAt) }}</div>
      </div>
      <div v-if="activeRecipes.length === 0" class="list-empty">No recipes yet.</div>
    </div>

    <!-- Archived section -->
    <div class="archived-section">
      <button class="archived-toggle" @click="showArchived = !showArchived">
        <span class="toggle-arrow">{{ showArchived ? '▾' : '▸' }}</span>
        Archived Recipes
        <span v-if="archivedRecipes.length" class="archive-count">({{ archivedRecipes.length }})</span>
      </button>

      <div v-if="showArchived" class="list-section archived-list">
        <div
          v-for="r in archivedRecipes"
          :key="r.id"
          class="list-item archived-item"
          :class="{ selected: r.id === selectedId }"
          @click="$emit('select', r.id)"
        >
          <div class="item-title">{{ r.title || 'Untitled' }}</div>
          <div class="item-date">Archived {{ formatDate(r.updatedAt) }}</div>
        </div>
        <div v-if="archivedRecipes.length === 0" class="list-empty">No archived recipes.</div>
      </div>
    </div>
  </aside>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ListRecipes, ListArchivedRecipes } from '../../wailsjs/go/main/App'

defineProps({ selectedId: { type: Number, default: null } })
defineEmits(['select', 'new', 'import'])

const activeRecipes = ref([])
const archivedRecipes = ref([])
const showArchived = ref(false)

async function refresh() {
  try {
    const [active, archived] = await Promise.all([ListRecipes(), ListArchivedRecipes()])
    activeRecipes.value = active ?? []
    archivedRecipes.value = archived ?? []
  } catch (e) {
    console.error('Failed to load recipes:', e)
  }
}

defineExpose({ refresh })
onMounted(refresh)

function formatDate(iso) {
  if (!iso) return ''
  return new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', year: 'numeric' }).format(new Date(iso))
}
</script>
