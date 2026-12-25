<template>
  <div class="tag-option-select">
    <el-select
      :model-value="selectedTag"
      style="width:100%"
      filterable
      allow-create
      default-first-option
      clearable
      :loading="loading"
      :placeholder="placeholder"
      @update:model-value="onTagChange"
    >
      <el-option v-for="tg in visibleTags" :key="tg" :label="tg" :value="tg" />
    </el-select>
    <div v-if="showExitNode" class="tag-option-extra">
      <el-input
        :model-value="parsed.exit_node"
        clearable
        :placeholder="t('singbox.protocol.endpoint.ts.exitNodePlaceholder')"
        @update:model-value="onExitNodeInput"
      >
        <template #prepend>{{ t('singbox.protocol.endpoint.ts.exitNode') }}</template>
      </el-input>
    </div>
    <div v-if="showPeer" class="tag-option-extra">
      <el-select
        :model-value="parsed.peer"
        style="width:100%"
        filterable
        allow-create
        default-first-option
        clearable
        :placeholder="t('singbox.protocol.wireguard.peerTag')"
        @update:model-value="onPeerChange"
      >
        <el-option v-for="p in peerOptions" :key="p" :label="p" :value="p" />
      </el-select>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  cachedEndpointMeta, cachedOutboundTags, loadOutboundTags,
} from '../utils/useOutboundTags'
import { buildTagOption, normalizeTagOption } from '../utils/singboxTagOptions'

// Tag Options 引用选择器（sing-box 1.15 beta.5）：
//   标签下拉保持原有体验；选中 Tailscale 端点可填 exit_node（名称/IP），
//   选中 WireGuard 端点可选 peer（peers[].tag）；未填写附加选项时输出字符串。
const { t } = useI18n()
const props = defineProps({
  modelValue: { type: [String, Object], default: '' },
  serverId: { type: Number, default: 0 },
  // 外部已加载 tag 列表（如路由页 outboundTags）；不传则组件自行按节点加载
  tags: { type: Array, default: null },
  excludeTag: { type: String, default: '' },
  placeholder: { type: String, default: '' },
})
const emit = defineEmits(['update:modelValue', 'change'])

const loading = ref(false)
const localTags = ref(props.tags ? [...props.tags] : cachedOutboundTags(props.serverId))
const meta = ref(cachedEndpointMeta(props.serverId))
const parsed = computed(() => normalizeTagOption(props.modelValue))
const selectedTag = computed(() => parsed.value.tag)
const metaEntry = computed(() => meta.value[selectedTag.value])

const visibleTags = computed(() => {
  const list = props.tags ? [...props.tags] : localTags.value
  const result = []
  const push = (tg) => {
    const s = String(tg || '').trim()
    if (!s || s === props.excludeTag || result.includes(s)) return
    result.push(s)
  }
  if (selectedTag.value && selectedTag.value !== props.excludeTag) push(selectedTag.value)
  for (const tg of list) push(tg)
  return result
})

// 端点类型未知（订阅模板 / 元数据加载失败）时，若已有选项则继续展示以便保留编辑
const showExitNode = computed(() =>
  metaEntry.value?.type === 'tailscale' || (!metaEntry.value && !!parsed.value.exit_node)
)
const showPeer = computed(() =>
  metaEntry.value?.type === 'wireguard' || (!metaEntry.value && !!parsed.value.peer)
)
const peerOptions = computed(() => {
  const list = [...(metaEntry.value?.peers || [])]
  const current = parsed.value.peer
  if (current && !list.includes(current)) list.unshift(current)
  return list
})

function emitValue(value) {
  emit('update:modelValue', value)
  emit('change', value)
}

function onTagChange(value) {
  const tag = typeof value === 'string' ? value.trim() : ''
  const old = parsed.value
  const entry = tag ? meta.value[tag] : null
  const opts = {}
  // 仅保留与目标端点类型匹配的旧选项
  if (entry?.type === 'tailscale' && old.exit_node) opts.exit_node = old.exit_node
  if (entry?.type === 'wireguard' && old.peer && (!entry.peers?.length || entry.peers.includes(old.peer))) {
    opts.peer = old.peer
  }
  emitValue(buildTagOption(tag, opts, entry))
}

function onExitNodeInput(value) {
  const tag = parsed.value.tag
  if (!tag) return
  const opts = {
    exit_node: value || '',
    peer: showPeer.value ? parsed.value.peer : '',
  }
  emitValue(buildTagOption(tag, opts, metaEntry.value))
}

function onPeerChange(value) {
  const tag = parsed.value.tag
  if (!tag) return
  const opts = {
    exit_node: showExitNode.value ? parsed.value.exit_node : '',
    peer: value || '',
  }
  emitValue(buildTagOption(tag, opts, metaEntry.value))
}

async function load() {
  if (!props.serverId) return
  loading.value = true
  try {
    const tags = await loadOutboundTags(props.serverId)
    meta.value = cachedEndpointMeta(props.serverId)
    if (!props.tags) localTags.value = tags
  } finally {
    loading.value = false
  }
}

watch(() => props.tags, (val) => {
  if (val) localTags.value = [...val]
})
watch(() => props.serverId, () => {
  localTags.value = props.tags ? [...props.tags] : cachedOutboundTags(props.serverId)
  meta.value = cachedEndpointMeta(props.serverId)
  load()
})

onMounted(load)
</script>

<style scoped>
.tag-option-select { width: 100%; }
.tag-option-extra { margin-top: 6px; }
</style>
