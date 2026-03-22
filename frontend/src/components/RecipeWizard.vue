<template>
  <div class="recipe-wizard" @keydown.meta.s.prevent="save" @keydown.ctrl.s.prevent="save">
    <div class="wizard-header">
      <h2>{{ isNew ? 'New Recipe' : 'Edit Recipe' }}</h2>
      <div class="wizard-header-actions">
        <button class="btn btn-secondary" @click="$emit('cancel')">Cancel</button>
        <button class="btn btn-primary" :disabled="saving" @click="save">
          {{ saving ? 'Saving…' : 'Save Recipe' }}
        </button>
      </div>
    </div>

    <p v-if="error" class="form-error">{{ error }}</p>

    <div class="wizard-body">
      <!-- Left column: form fields -->
      <div class="wizard-form">
        <div class="form-group">
          <label class="form-label">Title</label>
          <input class="form-input" type="text" v-model="title" placeholder="e.g. Sourdough Boule" />
        </div>

        <div class="form-group">
          <label class="form-label">Description</label>
          <input class="form-input" type="text" v-model="description" placeholder="Short summary" />
        </div>

        <div class="form-group">
          <label class="form-label">Author <span class="form-hint-inline">(optional — shown in export footer)</span></label>
          <input class="form-input" type="text" v-model="author" placeholder="Your name" />
        </div>

        <div class="form-group">
          <label class="form-label">Recipe Photo <span class="form-hint-inline">(optional)</span></label>
          <div class="image-upload-area">
            <img v-if="imageData" :src="imageData" class="image-preview-thumb" alt="Recipe preview" />
            <input type="file" accept="image/*" @change="onImageFile" ref="imageInput" style="display:none" />
            <button type="button" class="btn btn-secondary btn-sm" @click="imageInput.click()">
              {{ imageData ? 'Change Photo' : 'Add Photo' }}
            </button>
            <button v-if="imageData" type="button" class="btn btn-sm" @click="imageData = ''">Remove</button>
          </div>
        </div>

        <div class="form-group" v-if="!isNew">
          <div class="meta-timestamps">
            <span>Created: {{ formatDate(createdAt) }}</span>
            <span>Updated: {{ formatDate(updatedAt) }}</span>
          </div>
        </div>

        <div class="form-group">
          <label class="form-label">Ingredients</label>
          <IngredientTable v-model="ingredients" />
        </div>

        <div class="form-group doughball-group">
          <label class="form-label">Doughball size adjustments</label>
          <div class="doughball-inputs">
            <div class="doughball-field">
              <label>Warm proof (% fill)</label>
              <input class="form-input" type="number" v-model.number="doughballWarmPct" min="0" max="100" step="0.5" placeholder="0" />
            </div>
            <div class="doughball-field">
              <label>Cold proof (% fill)</label>
              <input class="form-input" type="number" v-model.number="doughballColdPct" min="0" max="100" step="0.5" placeholder="0" />
            </div>
          </div>
          <p class="form-hint">
            Enter the % of the vessel to fill with raw dough. Lower % = more rise expected. 0 = no adjustment.
          </p>
        </div>

        <div class="form-group">
          <label class="form-label">
            Instructions
            <button class="tips-toggle" type="button" @click="showTips = !showTips">
              {{ showTips ? 'Hide tips' : 'Editing tips' }}
            </button>
          </label>

          <div v-if="showTips" class="editing-tips">
            <div class="tips-section">
              <div class="tips-heading">Formatting</div>
              <div class="tips-grid">
                <code>**bold**</code>       <span>→ <strong>bold</strong></span>
                <code>*italic*</code>       <span>→ <em>italic</em></span>
                <code>## Step Title</code>  <span>→ section heading</span>
                <code>- item</code>         <span>→ bullet list</span>
                <code>1. item</code>        <span>→ numbered step</span>
              </div>
            </div>
            <div class="tips-section">
              <div class="tips-heading">Shortcuts</div>
              <div class="tips-grid">
                <code>{180C}</code>  <span>→ 180°C (356°F)</span>
                <code>{350F}</code>  <span>→ 350°F (177°C)</span>
                <code>1/2</code>     <span>→ ½ &nbsp;(also 1/3, 1/4, 3/4…)</span>
              </div>
            </div>
          </div>

          <div class="instructions-editor">
            <textarea
              class="form-input instructions-textarea"
              v-model="instructions"
              placeholder="Describe your method here. Markdown is supported."
              rows="16"
            ></textarea>
            <div class="markdown-preview markdown-body" v-html="previewHtml"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { marked } from 'marked'
import { expandTemps, expandFractions } from '../utils/temps.js'
import { GetRecipe, CreateRecipe, UpdateRecipe } from '../../wailsjs/go/main/App'
import IngredientTable from './IngredientTable.vue'

const props = defineProps({ recipeId: { type: Number, default: null } })
const emit = defineEmits(['saved', 'cancel'])

const isNew = computed(() => !props.recipeId)

const title = ref('')
const description = ref('')
const author = ref('')
const imageData = ref('')
const instructions = ref('')
const ingredients = ref([])
const doughballWarmPct = ref(0)
const doughballColdPct = ref(0)
const createdAt = ref(null)
const updatedAt = ref(null)
const saving = ref(false)
const error = ref('')
const showTips = ref(false)
const imageInput = ref(null)

const previewHtml = computed(() => marked.parse(expandFractions(expandTemps(instructions.value || ''))))

onMounted(async () => {
  if (!props.recipeId) return
  try {
    const r = await GetRecipe(props.recipeId)
    title.value = r.title
    description.value = r.description
    instructions.value = r.instructions
    ingredients.value = (r.ingredients || []).map(ing => ({
      ...ing,
      rawValue: buildRawValue(ing),
    }))
    doughballWarmPct.value = r.doughballWarmPct
    doughballColdPct.value = r.doughballColdPct
    author.value = r.author || ''
    imageData.value = r.imageData || ''
    createdAt.value = r.createdAt
    updatedAt.value = r.updatedAt
  } catch (e) {
    error.value = `Failed to load recipe: ${e}`
  }
})

async function save() {
  if (!title.value.trim()) { error.value = 'A title is required.'; return }
  saving.value = true
  error.value = ''
  const payload = {
    title: title.value.trim(),
    description: description.value.trim(),
    instructions: instructions.value,
    doughballWarmPct: doughballWarmPct.value || 0,
    doughballColdPct: doughballColdPct.value || 0,
    author: author.value.trim(),
    imageData: imageData.value,
    ingredients: ingredients.value,
  }
  try {
    const saved = isNew.value
      ? await CreateRecipe(payload)
      : await UpdateRecipe(props.recipeId, payload)
    emit('saved', saved.id)
  } catch (e) {
    error.value = `Failed to save: ${e}`
  } finally {
    saving.value = false
  }
}

function formatDate(iso) {
  if (!iso) return '—'
  return new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(iso))
}

function onImageFile(e) {
  const file = e.target.files[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = (ev) => { imageData.value = ev.target.result }
  reader.readAsDataURL(file)
}

function buildRawValue(ing) {
  if (!ing.value && !ing.unit) return ''
  if (ing.inputType === 'percentage') return `${ing.value}%`
  if (ing.inputType === 'perpart') return `${ing.value} ${ing.unit || 'whole'}`
  return `${ing.value}${ing.unit || 'g'}`
}
</script>
