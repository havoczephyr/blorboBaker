<template>
  <div class="app-shell" @keydown.escape="closeModals" tabindex="-1">

    <!-- macOS titlebar: drag region + theme toggle -->
    <div class="titlebar" style="--wails-draggable: drag">
      <span class="titlebar-title">BlorboBaker</span>
      <button
        class="theme-toggle"
        style="--wails-draggable: no-drag"
        @click="toggleTheme"
        :title="isDark ? 'Switch to light mode' : 'Switch to dark mode'"
      >{{ isDark ? '☀️' : '🌙' }}</button>
    </div>

    <!-- Sidebar + main content row -->
    <div class="app-layout">
    <RecipeList
      ref="listRef"
      :selectedId="selectedId"
      @select="onSelect"
      @new="openNew"
      @import="doImport"
    />

    <!-- Main content area -->
    <main class="app-main">
      <RecipePreview
        v-if="currentView === 'list'"
        :recipeId="selectedId"
        @edit="openEdit"
        @export="openExport"
        @share="doShare"
        @archive="openArchive"
        @restore="doRestore"
        @permdelete="openPermDelete"
      />
      <RecipeWizard
        v-else-if="currentView === 'wizard'"
        :recipeId="editingRecipeId"
        @saved="onSaved"
        @cancel="currentView = 'list'"
      />
    </main>
    </div><!-- end .app-layout -->

    <!-- Modals -->
    <ExportDialog
      v-if="showExportDialog"
      :recipeId="exportTargetId"
      @close="showExportDialog = false"
    />

    <ArchiveConfirm
      v-if="showArchiveConfirm"
      :title="archiveTargetTitle"
      @confirm="doArchive"
      @close="showArchiveConfirm = false"
    />

    <PermanentDeleteConfirm
      v-if="showPermDeleteConfirm"
      :title="permDeleteTargetTitle"
      @confirm="doPermDelete"
      @close="showPermDeleteConfirm = false"
    />

    <!-- Toast notification -->
    <div v-if="toast" class="toast" :class="'toast-' + toast.type">{{ toast.message }}</div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, nextTick } from 'vue'
import RecipeList from './components/RecipeList.vue'
import RecipePreview from './components/RecipePreview.vue'
import RecipeWizard from './components/RecipeWizard.vue'
import ExportDialog from './components/ExportDialog.vue'
import ArchiveConfirm from './components/ArchiveConfirm.vue'
import PermanentDeleteConfirm from './components/PermanentDeleteConfirm.vue'
import { ArchiveRecipe, RestoreRecipe, PermanentlyDeleteRecipe, ShareRecipe, ImportRecipe } from '../wailsjs/go/main/App'

// ── Theme ─────────────────────────────────────────────────────────────────────
const theme = ref(localStorage.getItem('blorbo-theme') || 'light')
const isDark = computed(() => theme.value === 'dark')

watch(theme, (v) => {
  document.documentElement.dataset.theme = v
  localStorage.setItem('blorbo-theme', v)
}, { immediate: true })

function toggleTheme() {
  theme.value = isDark.value ? 'light' : 'dark'
}

// ── Navigation state ──────────────────────────────────────────────────────────
const currentView = ref('list')
const selectedId = ref(null)
const editingRecipeId = ref(null)
const listRef = ref(null)

// ── Modal state ───────────────────────────────────────────────────────────────
const showExportDialog = ref(false)
const exportTargetId = ref(null)

const showArchiveConfirm = ref(false)
const archiveTargetId = ref(null)
const archiveTargetTitle = ref('')

const showPermDeleteConfirm = ref(false)
const permDeleteTargetId = ref(null)
const permDeleteTargetTitle = ref('')

// ── Toast ─────────────────────────────────────────────────────────────────────
const toast = ref(null)
let toastTimer = null

function showToast(message, type = 'info') {
  clearTimeout(toastTimer)
  toast.value = { message, type }
  toastTimer = setTimeout(() => { toast.value = null }, 3500)
}

// ── Navigation handlers ───────────────────────────────────────────────────────
function onSelect(id) {
  selectedId.value = id
  currentView.value = 'list'
}

function openNew() {
  editingRecipeId.value = null
  currentView.value = 'wizard'
}

function openEdit(id) {
  editingRecipeId.value = id
  currentView.value = 'wizard'
}

async function onSaved(id) {
  currentView.value = 'list'
  selectedId.value = id
  await listRef.value?.refresh()
  showToast('Recipe saved.', 'success')
}

// ── Export ────────────────────────────────────────────────────────────────────
function openExport(id) {
  exportTargetId.value = id
  showExportDialog.value = true
}

// ── Share / Import ────────────────────────────────────────────────────────────
async function doShare(id) {
  try {
    const path = await ShareRecipe(id)
    if (path) showToast(`Saved to ${path}`, 'success')
  } catch (e) {
    showToast(`Share failed: ${e}`, 'error')
  }
}

async function doImport() {
  try {
    const r = await ImportRecipe()
    if (!r) return // user cancelled
    await listRef.value?.refresh()
    selectedId.value = r.id
    showToast(`"${r.title}" imported.`, 'success')
  } catch (e) {
    showToast(`Import failed: ${e}`, 'error')
  }
}

// ── Archive ───────────────────────────────────────────────────────────────────
function openArchive(id, title) {
  archiveTargetId.value = id
  archiveTargetTitle.value = title
  showArchiveConfirm.value = true
}

async function doArchive() {
  showArchiveConfirm.value = false
  try {
    await ArchiveRecipe(archiveTargetId.value)
    selectedId.value = null
    await listRef.value?.refresh()
    showToast('Recipe archived. Restore it any time from the Archived section.', 'info')
  } catch (e) {
    showToast(`Archive failed: ${e}`, 'error')
  }
}

// ── Restore ───────────────────────────────────────────────────────────────────
async function doRestore(id) {
  try {
    await RestoreRecipe(id)
    selectedId.value = null
    await listRef.value?.refresh()
    await nextTick()
    selectedId.value = id
    showToast('Recipe restored.', 'success')
  } catch (e) {
    showToast(`Restore failed: ${e}`, 'error')
  }
}

// ── Permanent delete ──────────────────────────────────────────────────────────
function openPermDelete(id, title) {
  permDeleteTargetId.value = id
  permDeleteTargetTitle.value = title
  showPermDeleteConfirm.value = true
}

async function doPermDelete() {
  showPermDeleteConfirm.value = false
  try {
    await PermanentlyDeleteRecipe(permDeleteTargetId.value)
    selectedId.value = null
    await listRef.value?.refresh()
    showToast('Recipe permanently deleted.', 'info')
  } catch (e) {
    showToast(`Delete failed: ${e}`, 'error')
  }
}

// ── Keyboard ──────────────────────────────────────────────────────────────────
function closeModals() {
  showExportDialog.value = false
  showArchiveConfirm.value = false
  showPermDeleteConfirm.value = false
}
</script>
