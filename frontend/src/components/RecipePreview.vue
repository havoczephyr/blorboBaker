<template>
  <div class="recipe-preview">
    <!-- Empty state -->
    <div v-if="!recipeId" class="preview-empty">
      <p>Select a recipe to preview it.</p>
    </div>

    <!-- Loaded recipe -->
    <template v-else-if="recipe">
      <div class="preview-toolbar">
        <h1 class="preview-title">{{ recipe.title }}</h1>
        <div class="toolbar-actions">
          <!-- Active recipe actions -->
          <template v-if="!recipe.archivedAt">
            <button class="btn btn-secondary" @click="$emit('edit', recipe.id)">Edit</button>
            <button class="btn btn-secondary" @click="$emit('share', recipe.id)">Share</button>
            <button class="btn btn-primary" @click="$emit('export', recipe.id)">Export</button>
          </template>
          <!-- Archived recipe actions -->
          <template v-else>
            <span class="archived-badge">Archived</span>
            <button class="btn btn-primary" @click="$emit('restore', recipe.id)">Restore</button>
            <button class="btn btn-danger" @click="$emit('permdelete', recipe.id, recipe.title)">Permanently Delete</button>
          </template>
        </div>
      </div>

      <div class="preview-meta">
        <span>Created {{ formatDate(recipe.createdAt) }}</span>
        <span>·</span>
        <span>Updated {{ formatDate(recipe.updatedAt) }}</span>
        <template v-if="recipe.author">
          <span>·</span>
          <span>By {{ recipe.author }}</span>
        </template>
      </div>

      <blockquote v-if="recipe.description" class="preview-description">{{ recipe.description }}</blockquote>

      <div v-if="recipe.imageData" class="preview-image">
        <img :src="recipe.imageData" alt="Recipe photo" />
      </div>

      <!-- Doughball settings (if set) -->
      <div v-if="recipe.doughballWarmPct || recipe.doughballColdPct" class="doughball-info">
        <span v-if="recipe.doughballWarmPct">🌡️ Warm proof: {{ recipe.doughballWarmPct }}% fill</span>
        <span v-if="recipe.doughballColdPct">❄️ Cold proof: {{ recipe.doughballColdPct }}% fill</span>
      </div>

      <!-- Ingredients table -->
      <div v-if="recipe.ingredients && recipe.ingredients.length" class="ingredients-section">
        <h3>Ingredients</h3>
        <table class="ingredients-view-table">
          <thead>
            <tr>
              <th>Ingredient</th>
              <th>Amount</th>
              <th>Type</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="ing in recipe.ingredients" :key="ing.id">
              <td>{{ ing.name }}<span v-if="ing.isFlour" class="flour-tag"> ★</span></td>
              <td>{{ formatIngredient(ing) }}</td>
              <td><span class="badge" :class="badgeClass(ing.inputType)">{{ ing.inputType }}</span></td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Instructions markdown preview -->
      <div v-if="recipe.instructions" class="instructions-section">
        <h3>Method</h3>
        <div class="markdown-body" v-html="instructionsHtml"></div>
      </div>

      <!-- Archive footer (active recipes only) -->
      <div v-if="!recipe.archivedAt" class="preview-footer">
        <button class="btn btn-archive" @click="$emit('archive', recipe.id, recipe.title)">
          Archive Recipe
        </button>
      </div>
    </template>

    <div v-else class="preview-empty">
      <p>Loading…</p>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, computed } from 'vue'
import { marked } from 'marked'
import { GetRecipe } from '../../wailsjs/go/main/App'
import { expandTemps, expandFractions } from '../utils/temps.js'

const props = defineProps({ recipeId: { type: Number, default: null } })
defineEmits(['edit', 'export', 'share', 'archive', 'restore', 'permdelete'])

const recipe = ref(null)

watch(() => props.recipeId, async (id) => {
  if (!id) { recipe.value = null; return }
  try {
    recipe.value = await GetRecipe(id)
  } catch (e) {
    console.error('Failed to load recipe:', e)
    recipe.value = null
  }
}, { immediate: true })

const instructionsHtml = computed(() =>
  recipe.value?.instructions
    ? marked.parse(expandFractions(expandTemps(recipe.value.instructions)))
    : ''
)

function formatDate(iso) {
  if (!iso) return ''
  return new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', year: 'numeric' }).format(new Date(iso))
}

function formatIngredient(ing) {
  if (ing.inputType === 'percentage') return `${ing.value}%`
  if (ing.inputType === 'perpart') return `${ing.value} ${ing.unit || 'whole'}`
  return `${ing.value}${ing.unit || 'g'}`
}

function badgeClass(inputType) {
  return {
    'badge-pct': inputType === 'percentage',
    'badge-weight': inputType === 'weight',
    'badge-part': inputType === 'perpart',
  }
}
</script>
