<template>
  <el-form label-width="120px" label-position="left">
    <el-form-item :label="t('protoCenter.inbounds.encryption')">
      <div style="display:flex;gap:8px;width:100%">
        <el-select v-model="rf.settings._encryptionType" style="flex:1;min-width:160px" clearable @change="onVlessEncryptionTypeChange">
          <el-option :label="t('protoCenter.inbounds.encryptionNone')" value="" />
          <el-option :label="t('proto2.x25519Classic')" value="x25519" />
          <el-option :label="t('protoCenter.inbounds.encryptionMlkem')" value="mlkem768" />
        </el-select>
        <el-select v-model="rf.settings._encryptionRtt" style="width:190px" :disabled="!rf.settings._encryptionType" @change="onVlessRttChange">
          <el-option :label="t('proto2.rtt1')" value="1rtt" />
          <el-option :label="t('proto2.rtt0')" value="0rtt" />
        </el-select>
        <el-button size="small" @click="generateVlessEnc" :disabled="!rf.settings._encryptionType">{{ t('protoCenter.tls.generate') }}</el-button>
      </div>
      <div class="hint">{{ t('protoCenter.inbounds.vlessEncryptionHint') }}</div>
      <div class="hint">{{ t('proto2.rttHint') }}</div>
    </el-form-item>
    <el-form-item :label="t('protoCenter.inbounds.encryptionKey')">
      <el-input v-model="rf.settings.encryption" placeholder="none" readonly />
      <div class="hint">{{ t('protoCenter.inbounds.clientKeyHint') }}</div>
    </el-form-item>
    <el-form-item :label="t('protoCenter.inbounds.decryptionKey')">
      <el-input v-model="rf.settings.decryption" placeholder="none" readonly />
      <div class="hint">{{ t('protoCenter.inbounds.serverKeyHint') }}</div>
    </el-form-item>
    <!-- 入站级默认 flow：Xray 会把 settings.flow 填给 flow 为空的用户（用户级优先）。
         只有 raw+tls/reality 才支持 vision，因此这里与用户级 Flow 一样按传输能力门控。 -->
    <el-form-item v-if="canEnableFlow" :label="t('proto2.defaultFlow')">
      <el-select v-model="rf.settings.flow" style="width:100%" clearable>
        <el-option :label="t('protoCenter.inbounds.encryptionNone')" value="" />
        <el-option label="xtls-rprx-vision" value="xtls-rprx-vision" />
      </el-select>
      <div class="hint">{{ t('proto2.defaultFlowHint') }}</div>
    </el-form-item>
    <el-divider content-position="left">
      {{ t('protoCenter.inbounds.users') }}
      <el-button size="small" type="primary" @click="addUser('vless')" style="margin-left:12px">+ {{ t('protoCenter.inbounds.addUser') }}</el-button>
    </el-divider>
    <div v-for="(u, ui) in rf.settings.clients" :key="ui">
      <XrayUserItem :user="u" :title="t('protoCenter.inbounds.user')" :index="ui" @remove="rf.settings.clients.splice(ui,1)">
        <el-form-item :label="t('protoCenter.inbounds.uuid')">
          <div style="display:flex;gap:8px">
            <el-input v-model="u.id" placeholder="UUID" style="flex:1" />
            <el-button size="small" @click="u.id = genUUID()">{{ t('protoCenter.tls.generate') }}</el-button>
          </div>
        </el-form-item>
        <el-form-item :label="t('protoCenter.inbounds.email')">
          <el-input v-model="u.email" placeholder="user@xray.com" />
        </el-form-item>
        <el-form-item v-if="canEnableFlow" :label="t('protoCenter.inbounds.flow')">
          <el-select v-model="u.flow" style="width:100%" clearable>
            <el-option :label="t('protoCenter.inbounds.encryptionNone')" value="" />
            <el-option label="xtls-rprx-vision" value="xtls-rprx-vision" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('protoCenter.inbounds.level')">
          <el-input-number v-model="u.level" :min="0" />
        </el-form-item>
      </XrayUserItem>
    </div>
    <!-- Vision Seed (settings level, only when any user has flow) -->
    <el-form-item v-if="canEnableFlow && hasFlowUser" :label="t('proto2.visionSeed')">
      <!-- 手机上 el-input-number 固定 25% + 自带加减按钮会把 input 挤成 0 宽（数字看不见）。
           改成可换行 + 隐藏控制按钮 + 最小宽度，保证窄屏也能看到四位种子。 -->
      <div style="display:flex;gap:4px;align-items:center;flex-wrap:wrap">
        <el-input-number
          v-for="(_, si) in 4"
          :key="si"
          v-model="getTestseed(rf.settings)[si]"
          :min="1"
          :controls="false"
          size="small"
          style="flex:1 1 64px;min-width:64px"
        />
        <el-button size="small" @click="randomSeed(rf.settings)">{{ t('protoCenter.inbounds.random') }}</el-button>
        <el-button size="small" @click="resetSeed(rf.settings)">{{ t('common.reset') }}</el-button>
      </div>
      <div class="hint">{{ t('protoCenter.inbounds.visionSeedHint') }}</div>
    </el-form-item>
  </el-form>
</template>

<script setup>
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import client from '../../../../../api/client'
import XrayUserItem from '../common/XrayUserItem.vue'
import { genUUID, genEmail, getTestseed, randomSeed, resetSeed, rewriteVlessEncRtt, vlessEncRttOf } from '../utils/xrayInboundUtils'

const props = defineProps({ rf: { type: Object, required: true }, serverId: Number, coreType: String })
const { t } = useI18n()

const apiBase = `/node-servers/${props.serverId}/binaries`

const canEnableFlow = computed(() => {
  const network = props.rf.streamSettings?.network || 'raw'
  const security = props.rf.streamSettings?.security || 'none'
  return network === 'raw' && (security === 'tls' || security === 'reality')
})

const hasFlowUser = computed(() => {
  // 默认流控也会让 flow 为空的用户继承 vision → Vision Seed 同样要显示。
  return !!props.rf.settings?.flow || (props.rf.settings?.clients || []).some(u => u.flow)
})

// 传输方式不再支持 vision（非 raw+tls/reality）时清掉默认流控，
// 否则所有 flow 为空的用户都会继承一个无效 flow，运行期握手失败。
watch(canEnableFlow, (ok) => {
  if (!ok && props.rf.settings?.flow) props.rf.settings.flow = ''
})

function addUser(proto) {
  // 迁移/手写入站可能只有 password（没有 clients 数组）→ 直接 push 会抛
  // "Cannot read properties of undefined (reading 'push')"，这里先补齐。
  if (!Array.isArray(props.rf.settings.clients)) props.rf.settings.clients = []
  // flow 是入站级参数：跟主账号同步（用户级优先，其次入站级 settings.flow）。
  // 主账号流式而新账号为空会被 xray 直接拒绝（client flow is empty）。
  const main = props.rf.settings.clients[0] || {}
  props.rf.settings.clients.push({
    id: genUUID(), email: genEmail(),
    flow: main.flow || props.rf.settings.flow || '',
    level: 0, _quota: 'unlimited', _expiry: null, _usedUp: 0, _usedDown: 0
  })
}

function ensureRttMode() {
  const rtt = props.rf.settings._encryptionRtt
  if (rtt !== '0rtt' && rtt !== '1rtt') {
    props.rf.settings._encryptionRtt = vlessEncRttOf(props.rf.settings.encryption)
  }
  return props.rf.settings._encryptionRtt
}

// 只改前缀、不换密钥：已有入站可原地 0rtt <-> 1rtt 切换（旧订阅/旧客户端继续兼容）。
function onVlessRttChange(val) {
  const rtt = val === '0rtt' ? '0rtt' : '1rtt'
  props.rf.settings._encryptionRtt = rtt
  const cur = props.rf.settings.encryption
  if (cur && cur !== 'none') {
    props.rf.settings.encryption = rewriteVlessEncRtt(cur, rtt)
  }
}

async function generateVlessEnc() {
  const encType = props.rf.settings._encryptionType
  if (!encType) {
    ElMessage.warning(t('protoCenter.inbounds.selectTypeFirst'))
    return
  }
  const rtt = ensureRttMode()
  try {
    const data = await client.post(`${apiBase}/vlessenc`, null, { params: { rtt } })
    if (data && data.auths && data.auths.length > 0) {
      const auth = data.auths.find(a => a.id === encType)
      if (auth) {
        props.rf.settings.encryption = rewriteVlessEncRtt(auth.encryption || '', rtt)
        props.rf.settings.decryption = auth.decryption || ''
        ElMessage.success(t('protoCenter.tls.generateSuccess'))
      } else {
        ElMessage.error(t('protoCenter.inbounds.noMatchingEncryptionType'))
      }
    }
  } catch (e) {
    ElMessage.error(t('protoCenter.reality.generateFailed'))
  }
}

async function onVlessEncryptionTypeChange(val) {
  if (val) {
    await generateVlessEnc()
  } else {
    props.rf.settings.encryption = 'none'
    props.rf.settings.decryption = 'none'
  }
}
</script>