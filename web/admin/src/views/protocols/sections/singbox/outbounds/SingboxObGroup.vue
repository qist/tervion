<template>
  <el-form label-width="150px" label-position="left">
    <el-form-item :label="t('singbox.outboundGroup.tag')">
      <el-input v-model="model.tag" :placeholder="t('singbox.outboundGroup.tagPlaceholder')" @change="emit" />
    </el-form-item>
    <el-form-item :label="t('singbox.obProtocol.outbounds')">
      <div style="width:100%">
        <div v-for="(member, idx) in model._outbounds || []" :key="idx" class="member-row">
          <TagOptionSelect
            :model-value="member"
            :server-id="serverId"
            :tags="outbounds"
            style="flex:1"
            @update:model-value="v => setMember(idx, v)"
          />
          <el-button size="small" type="danger" text @click="removeMember(idx)">X</el-button>
        </div>
        <el-button size="small" type="primary" plain @click="addMember">{{ t('singbox.outboundGroup.addMember') }}</el-button>
      </div>
    </el-form-item>
    <el-form-item v-if="model.type === 'selector'" :label="t('singbox.obProtocol.default')">
      <TagOptionSelect
        :model-value="model.default || ''"
        :server-id="serverId"
        :tags="outbounds"
        @update:model-value="setDefault"
      />
    </el-form-item>
    <template v-if="model.type === 'urltest'">
      <el-form-item :label="t('singbox.obProtocol.url')">
        <el-input v-model="model.url" placeholder="https://www.gstatic.com/generate_204" @change="emit" />
      </el-form-item>
      <el-form-item :label="t('singbox.obProtocol.interval')">
        <el-input v-model="model.interval" placeholder="3m" @change="emit" />
      </el-form-item>
      <el-form-item :label="t('singbox.obProtocol.tolerance')">
        <el-input-number v-model="model.tolerance" :min="0" style="width:100%" @change="emit" />
      </el-form-item>
      <el-form-item :label="t('singbox.obProtocol.idleTimeout')">
        <el-input v-model="model.idle_timeout" placeholder="30m" @change="emit" />
        <div class="hint">{{ t('singbox.obProtocol.idleTimeoutHint') }}</div>
      </el-form-item>
    </template>
    <el-form-item :label="t('singbox.obProtocol.interruptConns')">
      <el-switch v-model="model.interrupt_exist_connections" @change="emit" />
    </el-form-item>
  </el-form>
</template>

<script setup>
// selector / urltest 出站（组类型专属设置）
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { cachedOutboundTags, loadOutboundTags } from '../utils/useOutboundTags'
import { tagOptionTag } from '../utils/singboxTagOptions'
import TagOptionSelect from '../common/TagOptionSelect.vue'
const { t } = useI18n()
const props = defineProps({ model: { type: Object, required: true }, serverId: { type: Number, default: 0 } })
const emitFn = defineEmits(['update'])
function emit() { emitFn('update') }

// 成员与默认出口从本节点出站/端点 tag 里选，并支持 Tag Options（exit_node / peer）。
const outbounds = ref(cachedOutboundTags(props.serverId))

// 兼容旧的 _outboundsStr 模型：首次挂载时转为 _outbounds 数组
if (!Array.isArray(props.model._outbounds)) {
  props.model._outbounds = String(props.model._outboundsStr || '')
    .split(/[,\s]+/).map(s => s.trim()).filter(Boolean)
}

function syncLegacyStr() {
  props.model._outboundsStr = (props.model._outbounds || []).map(tagOptionTag).filter(Boolean).join(', ')
}
function addMember() {
  if (!Array.isArray(props.model._outbounds)) props.model._outbounds = []
  props.model._outbounds.push('')
  emit()
}
function removeMember(idx) {
  props.model._outbounds.splice(idx, 1)
  syncLegacyStr()
  emit()
}
function setMember(idx, value) {
  props.model._outbounds[idx] = value
  syncLegacyStr()
  emit()
}
function setDefault(value) {
  props.model.default = value
  emit()
}

onMounted(() => loadOutboundTags(props.serverId).then(tags => { outbounds.value = tags }))
</script>

<style scoped>
.hint { color: #909399; font-size: 12px; margin-top: 4px; }
.member-row { display: flex; align-items: flex-start; gap: 6px; margin-bottom: 6px; }
</style>
