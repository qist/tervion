<template>
  <el-form label-width="160px" label-position="left">
    <el-alert type="info" :closable="false" show-icon style="margin-bottom:12px"
      :title="t('singbox.protocol.endpoint.tailcat.outboundHint')" />

    <el-form-item :label="t('singbox.protocol.wireguard.privateKey')">
      <el-input v-model="model.private_key" show-password @change="emit" />
      <div class="hint">{{ t('singbox.protocol.endpoint.tailcat.keyHint') }}</div>
    </el-form-item>
    <el-form-item :label="t('singbox.protocol.endpoint.tailcat.serverPublicKey')">
      <el-input v-model="model.server_public_key" @change="emit" />
    </el-form-item>
    <el-form-item :label="t('singbox.protocol.endpoint.tailcat.serverDiscoKey')">
      <el-input v-model="model.server_disco_key" @change="emit" />
    </el-form-item>
    <el-form-item :label="t('singbox.protocol.wireguard.preSharedKey')">
      <el-input v-model="model.pre_shared_key" show-password @change="emit" />
    </el-form-item>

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
    <div class="hint">{{ t('singbox.protocol.endpoint.tailcat.derpHint') }}</div>
  </el-form>
</template>

<script setup>
// Tailcat 出站：option/tailcat.go TailcatOutboundOptions
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
defineProps({ model: { type: Object, required: true } })
const emitFn = defineEmits(['update'])
function emit() { emitFn('update') }
</script>

<style scoped>
.hint { font-size: 12px; color: var(--el-text-color-secondary); margin-top: 4px; }
</style>
