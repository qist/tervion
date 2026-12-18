<template>
  <el-form label-width="160px" label-position="left">
    <el-alert type="info" :closable="false" show-icon style="margin-bottom:12px"
      :title="t('singbox.protocol.endpoint.tailcat.inboundHint')" />

    <el-form-item :label="t('singbox.protocol.wireguard.privateKey')">
      <el-input v-model="model.private_key" show-password @change="emit" />
      <div class="hint">{{ t('singbox.protocol.endpoint.tailcat.keyHint') }}</div>
    </el-form-item>
    <el-form-item :label="t('singbox.protocol.wireguard.preSharedKey')">
      <el-input v-model="model.pre_shared_key" show-password @change="emit" />
    </el-form-item>

    <el-divider content-position="left">{{ t('singbox.protocol.endpoint.ovpn.users') }}</el-divider>
    <div v-for="(u, ui) in model.users" :key="ui" class="peer-item">
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px">
        <span style="font-weight:600">{{ t('singbox.protocol.endpoint.ovpn.user') }} #{{ ui + 1 }}</span>
        <el-button size="small" type="danger" text @click="removeUser(ui)">{{ t('common.delete') }}</el-button>
      </div>
      <el-form label-width="100px" label-position="left" size="small">
        <el-form-item :label="t('singbox.protocol.endpoint.tailcat.userName')">
          <el-input v-model="u.name" @change="emit" />
        </el-form-item>
        <el-form-item :label="t('singbox.protocol.wireguard.publicKey')">
          <el-input v-model="u.public_key" @change="emit" />
        </el-form-item>
      </el-form>
    </div>
    <el-button size="small" @click="addUser">+ {{ t('singbox.protocol.endpoint.ovpn.addUser') }}</el-button>

    <el-divider content-position="left">DERP</el-divider>
    <el-form-item :label="t('singbox.protocol.endpoint.tailcat.derpMapUrl')">
      <el-input v-model="model.derp_map_url" placeholder="https://tailcat.dev/derpmap.json" @change="emit" />
    </el-form-item>
    <el-form-item :label="t('singbox.protocol.endpoint.tailcat.derpRegion')">
      <el-input-number v-model="model.derp_region" :min="0" style="width:100%" @change="emit" />
    </el-form-item>
    <el-form-item :label="t('singbox.protocol.endpoint.tailcat.derpServers')">
      <el-input v-model="model._derpServersStr" type="textarea" :rows="4"
        placeholder='["derp.example.com:443"]' @change="emit" />
    </el-form-item>
    <el-form-item :label="t('singbox.protocol.endpoint.tailcat.httpClient')">
      <el-input v-model="model._httpClientStr" placeholder="http-client-tag / {json}" @change="emit" />
    </el-form-item>
    <div class="hint" style="margin-bottom:12px">{{ t('singbox.protocol.endpoint.tailcat.derpHint') }}</div>

    <el-divider content-position="left">{{ t('singbox.protocol.endpoint.masque.dialSection') }}</el-divider>
    <EndpointDialFields :model="model" :server-id="serverId" />
  </el-form>
</template>

<script setup>
// Tailcat 入站：option/tailcat.go TailcatInboundOptions（DERP + DialerOptions）
import { useI18n } from 'vue-i18n'
import EndpointDialFields from '../endpoints/EndpointDialFields.vue'

const { t } = useI18n()
const props = defineProps({
  model: { type: Object, required: true },
  serverId: { type: Number, default: 0 },
})
const emitFn = defineEmits(['update'])
function emit() { emitFn('update') }
function addUser() {
  if (!Array.isArray(props.model.users)) props.model.users = []
  props.model.users.push({ name: '', public_key: '' })
  emit()
}
function removeUser(i) {
  props.model.users.splice(i, 1)
  emit()
}
</script>

<style scoped>
.peer-item { border: 1px solid var(--el-border-color-lighter); border-radius: 4px; padding: 8px; margin-bottom: 8px; }
.hint { font-size: 12px; color: var(--el-text-color-secondary); margin-top: 4px; }
</style>
