<template>
  <el-container style="height:100vh">
    <el-aside v-if="!isMobile" width="220px" style="background:#304156">
      <h2 style="color:#fff;text-align:center;padding:20px 0;margin:0;font-size:18px">{{ t('common.appName') }}</h2>
      <el-menu :default-active="route.path" background-color="#304156" text-color="#bfcbd9" active-text-color="#409EFF" router @select="onMenuSelect">
        <el-menu-item v-for="item in menuItems" :key="item.path" :index="item.path">
          <el-icon><component :is="item.icon" /></el-icon><span>{{ t(item.title) }}</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    <!-- 移动端：侧栏改为抽屉，点汉堡按钮展开 -->
    <el-drawer v-if="isMobile" v-model="drawerOpen" direction="ltr" size="230px" :with-header="false" class="mobile-menu-drawer">
      <div style="background:#304156;min-height:100%">
        <h2 style="color:#fff;text-align:center;padding:20px 0;margin:0;font-size:18px">{{ t('common.appName') }}</h2>
        <el-menu :default-active="route.path" background-color="#304156" text-color="#bfcbd9" active-text-color="#409EFF" router @select="onMenuSelect($event); drawerOpen=false">
          <el-menu-item v-for="item in menuItems" :key="item.path" :index="item.path">
            <el-icon><component :is="item.icon" /></el-icon><span>{{ t(item.title) }}</span>
          </el-menu-item>
        </el-menu>
      </div>
    </el-drawer>
    <el-container>
      <el-header style="background:var(--el-bg-color);border-bottom:1px solid var(--el-border-color-light);display:flex;align-items:center;justify-content:flex-end;gap:16px">
        <el-icon v-if="isMobile" size="22" style="cursor:pointer;margin-right:auto" @click="drawerOpen=true"><Fold /></el-icon>
        <el-dropdown @command="setTheme">
          <span style="cursor:pointer;color:var(--el-text-color-regular);display:inline-flex;align-items:center;gap:6px">
            <el-icon><component :is="themeIcon" /></el-icon>
            {{ themeLabel }}
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="light">{{ t('common.themeLight') }}</el-dropdown-item>
              <el-dropdown-item command="dark">{{ t('common.themeDark') }}</el-dropdown-item>
              <el-dropdown-item command="system" divided>{{ t('common.themeSystem') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-dropdown @command="changeLocale">
          <span style="cursor:pointer;color:#409eff;display:inline-flex;align-items:center;gap:6px">
            <LangFlag v-if="currentLocale" :code="currentLocale.flag" :alt="currentLocale.name" />
            {{ currentLocaleName }}
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-for="loc in availableLocales" :key="loc.code" :command="loc.code">
                <LangFlag :code="loc.flag" :alt="loc.name" />
                <span style="margin-left:6px">{{ loc.name }}</span>
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-dropdown @command="handleCommand">
          <span style="cursor:pointer">{{ authStore.username }} <el-icon><ArrowDown /></el-icon></span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="password">{{ t('auth.changePassword') }}</el-dropdown-item>
              <el-dropdown-item command="twofa">{{ twofaStatus.enabled ? t('auth.twofaDisableMenu') : t('auth.twofaEnableMenu') }}</el-dropdown-item>
              <el-dropdown-item command="passkey">{{ t('auth.passkeyManage') }}</el-dropdown-item>
              <el-dropdown-item command="apitokens">{{ t('auth.apiTokens') }}</el-dropdown-item>
              <el-dropdown-item command="logout" divided>{{ t('auth.logout') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-header>
      <el-main style="background:var(--el-fill-color-lighter);padding:20px"><router-view :key="viewKey" /></el-main>
    </el-container>
  </el-container>

  <!-- Change Password Dialog -->
  <el-dialog v-model="pwdVisible" :title="t('auth.changePassword')" width="400">
    <el-form :model="pwdForm" label-width="100px">
      <el-form-item :label="t('auth.oldPassword')">
        <el-input v-model="pwdForm.old_password" type="password" show-password />
      </el-form-item>
      <el-form-item :label="t('auth.newPassword')">
        <el-input v-model="pwdForm.new_password" type="password" show-password />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="pwdVisible=false">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="pwdSaving" @click="handleChangePassword">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>

  <!-- Passkey Management Dialog -->
  <el-dialog v-model="passkeyVisible" :title="t('auth.passkeyManage')" width="600">
    <div v-if="!passkeyPageAvailable" style="color:#e6a23c;font-size:13px;line-height:1.6;margin-bottom:12px">
      {{ t('auth.passkeyUnavailableHint') }}
    </div>
    <div class="table-scroll">
    <el-table :data="passkeyList" style="width:100%" :empty-text="t('auth.passkeyEmpty')">
      <el-table-column :label="t('common.name')" prop="name" />
      <el-table-column :label="t('auth.passkeyRp')" prop="rpid" width="180" />
      <el-table-column :label="t('auth.passkeyAddedAt')" width="180">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column :label="t('common.action')" width="90">
        <template #default="{ row }">
          <el-button link type="danger" @click="handleDeletePasskey(row)">{{ t('common.delete') }}</el-button>
        </template>
      </el-table-column>
    </el-table>
    </div>
    <template #footer>
      <el-button :loading="passkeyRegistering" :disabled="!passkeyPageAvailable" @click="handleAddPasskey">
        {{ t('auth.passkeyRegister') }}
      </el-button>
    </template>
  </el-dialog>

  <!-- 2FA（双步验证）管理 Dialog -->
  <el-dialog v-model="twofaVisible" :title="t('auth.twofaManage')" width="520">
    <!-- 已启用：状态 -->
    <template v-if="twofaStatus.enabled">
      <el-alert :title="t('auth.twofaEnabledStatus')" type="success" :closable="false" show-icon style="margin-bottom:14px" />
      <div style="font-size:13px;color:#666;margin-bottom:6px">
        {{ t('auth.twofaRecoveryLeft') }}：<b>{{ twofaStatus.recovery_codes }}</b>
      </div>
      <div style="font-size:12px;color:#909399;line-height:1.6">{{ t('auth.twofaEnabledHint') }}</div>
    </template>

    <!-- 未启用：绑定向导步骤 1：说明 + 当前密码确认 -->
    <template v-else-if="twofaStep === 'intro'">
      <div style="font-size:13px;color:#666;line-height:1.7;margin-bottom:14px">{{ t('auth.twofaIntro') }}</div>
      <el-form label-position="top">
        <el-form-item :label="t('auth.currentPassword')">
          <el-input v-model="twofaPassword" type="password" show-password @keyup.enter="twofaStartSetup" />
        </el-form-item>
      </el-form>
    </template>

    <!-- 步骤 2：扫码 + 输入动态码验证启用 -->
    <template v-else-if="twofaStep === 'scan'">
      <div style="text-align:center">
        <img v-if="twofaQrUrl" :src="twofaQrUrl" alt="TOTP QR" style="width:200px;height:200px" />
      </div>
      <div style="text-align:center;font-size:12px;color:#909399;margin:8px 0">
        {{ t('auth.twofaScanHint') }}
      </div>
      <el-form label-position="top">
        <el-form-item :label="t('auth.twofaManualKey')">
          <el-input :model-value="twofaSecret" readonly>
            <template #append><el-button link @click="copyTwofaSecret">{{ t('common.copy') }}</el-button></template>
          </el-input>
        </el-form-item>
        <el-form-item :label="t('auth.twofaCodeLabel')">
          <el-input v-model="twofaCode" maxlength="6" placeholder="123456" autocomplete="one-time-code" inputmode="numeric" name="otp" @keyup.enter="twofaEnable" />
        </el-form-item>
      </el-form>
    </template>

    <!-- 步骤 3：恢复码展示（必须保存） -->
    <template v-else-if="twofaStep === 'recovery'">
      <el-alert :title="t('auth.twofaSaveHint')" type="warning" :closable="false" show-icon style="margin-bottom:12px" />
      <div style="background:#f7f8fa;border-radius:6px;padding:14px;font-family:monospace;font-size:14px;line-height:2;display:grid;grid-template-columns:1fr 1fr;gap:2px 20px">
        <span v-for="(code, i) in twofaRecovery" :key="i">{{ code }}</span>
      </div>
      <div style="font-size:12px;color:#909399;margin-top:10px">{{ t('auth.twofaRecoveryLostHint') }}</div>
      <div style="text-align:center;margin-top:14px">
        <el-button type="primary" plain :loading="twofaBusy" @click="downloadRecoveryCodes">{{ t('auth.twofaDownload') }}</el-button>
      </div>
    </template>

    <!-- footer：按状态渲染不同按钮 -->
    <template #footer>
      <template v-if="twofaStatus.enabled">
        <el-button @click="twofaRegenerate">{{ t('auth.twofaRegenerate') }}</el-button>
        <el-button type="danger" plain @click="twofaDisable">{{ t('auth.twofaDisable') }}</el-button>
      </template>
      <template v-else-if="twofaStep === 'intro'">
        <el-button @click="twofaVisible=false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="twofaBusy" :disabled="!twofaPassword" @click="twofaStartSetup">{{ t('common.next') }}</el-button>
      </template>
      <template v-else-if="twofaStep === 'scan'">
        <el-button @click="twofaStep='intro'">{{ t('common.back') }}</el-button>
        <el-button type="primary" :loading="twofaBusy" :disabled="twofaCode.length !== 6" @click="twofaEnable">{{ t('auth.twofaVerify') }}</el-button>
      </template>
      <template v-else-if="twofaStep === 'recovery'">
        <el-button type="primary" @click="twofaVisible=false; loadTwofaStatus()">{{ t('auth.twofaSaved') }}</el-button>
      </template>
    </template>
  </el-dialog>

  <!-- API 令牌管理 Dialog -->
  <el-dialog v-model="apiTokensVisible" :title="t('auth.apiTokens')" width="min(900px, 96vw)">
    <div style="font-size:13px;color:var(--el-text-color-secondary);line-height:1.7;margin-bottom:12px">
      {{ t('auth.apiTokensHint') }}
    </div>

    <el-alert v-if="createdApiToken" type="success" :closable="false" show-icon style="margin-bottom:14px">
      <template #title>{{ t('auth.apiTokenCreatedTitle') }}</template>
      <div style="display:flex;gap:8px;align-items:center;margin-top:8px;flex-wrap:wrap">
        <el-input :model-value="createdApiToken" readonly style="flex:1;min-width:240px;font-family:monospace">
          <template #append>
            <el-button @click="copyApiToken">{{ t('common.copy') }}</el-button>
          </template>
        </el-input>
        <el-button @click="dismissCreatedToken">{{ t('auth.apiTokenSaved') }}</el-button>
      </div>
      <div style="font-size:12px;color:#e6a23c;margin-top:6px">{{ t('auth.apiTokenCreatedHint') }}</div>
    </el-alert>

    <el-form :inline="true" @submit.prevent>
      <el-form-item :label="t('auth.apiTokenName')">
        <el-input v-model="apiTokenForm.name" maxlength="100" :placeholder="t('auth.apiTokenNamePlaceholder')" style="width:190px" />
      </el-form-item>
      <el-form-item :label="t('auth.apiTokenScope')">
        <el-select v-model="apiTokenForm.scope" style="width:120px">
          <el-option :label="t('auth.apiTokenScopeRead')" value="read" />
          <el-option :label="t('auth.apiTokenScopeWrite')" value="write" />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('auth.apiTokenRole')">
        <el-select v-model="apiTokenForm.role" style="width:140px">
          <el-option v-for="r in apiTokenRoleOptions" :key="r" :label="t(`user.roles.${roleI18nKey(r)}`)" :value="r" />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('auth.apiTokenOperationAllowlist')">
        <el-select
          v-model="apiTokenForm.operation_allowlist"
          multiple
          collapse-tags
          collapse-tags-tooltip
          :disabled="apiTokenForm.scope !== 'write' || apiTokenForm.unrestricted_writes"
          :placeholder="t('auth.apiTokenOperationAllowlistPlaceholder')"
          style="width:260px"
        >
          <el-option
            v-for="op in apiTokenWriteOperationOptions"
            :key="op.id"
            :label="t(op.labelKey)"
            :value="op.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('auth.apiTokenUnrestrictedWrites')">
        <el-switch v-model="apiTokenForm.unrestricted_writes" :disabled="apiTokenForm.scope !== 'write'" />
      </el-form-item>
      <el-form-item :label="t('auth.apiTokenExpires')">
        <el-input-number v-model="apiTokenForm.expires_in_days" :min="1" :max="365" :step="1" style="width:130px" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="apiTokenCreating" @click="handleCreateApiToken">{{ t('auth.apiTokenCreate') }}</el-button>
      </el-form-item>
    </el-form>
    <div style="font-size:12px;color:#909399;line-height:1.6;margin:-6px 0 12px">
      <div>{{ t('auth.apiTokenScopeHint') }}</div>
      <div>{{ t('auth.apiTokenOperationAllowlistHint') }}</div>
    </div>

    <div class="table-scroll">
      <el-table :data="apiTokenList" v-loading="apiTokenLoading" style="width:100%" :empty-text="t('auth.apiTokenEmpty')">
        <el-table-column :label="t('auth.apiTokenName')" min-width="170">
          <template #default="{ row }">
            <div>{{ row.name }}</div>
            <div style="font-family:monospace;font-size:12px;color:#909399">{{ row.token_prefix }}…</div>
          </template>
        </el-table-column>
        <el-table-column :label="t('auth.apiTokenRole')" width="110">
          <template #default="{ row }">{{ t(`user.roles.${roleI18nKey(row.role)}`) }}</template>
        </el-table-column>
        <el-table-column :label="t('auth.apiTokenScope')" width="95">
          <template #default="{ row }">
            <el-tag size="small" :type="row.scope === 'write' ? 'warning' : 'info'">
              {{ row.scope === 'write' ? t('auth.apiTokenScopeWrite') : t('auth.apiTokenScopeRead') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('auth.apiTokenOperationAllowlist')" min-width="160">
          <template #default="{ row }">
            <template v-if="row.scope === 'write' && row.unrestricted_writes">
              <el-tag size="small" type="warning">{{ t('auth.apiTokenOperationAllowlistUnrestricted') }}</el-tag>
            </template>
            <template v-else-if="row.scope === 'write' && row.operation_allowlist?.length">
              <el-tag v-for="op in row.operation_allowlist" :key="op" size="small" style="margin:2px">
                {{ apiTokenOperationLabel(op) }}
              </el-tag>
            </template>
            <span v-else-if="row.scope === 'write'" style="color:#f56c6c">{{ t('auth.apiTokenOperationAllowlistDenied') }}</span>
            <span v-else style="color:#909399">-</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="100">
          <template #default="{ row }">
            <el-tag size="small" :type="apiTokenStatusType(row)">{{ apiTokenStatusLabel(row) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('auth.apiTokenExpiresAt')" width="170">
          <template #default="{ row }">{{ formatTime(row.expires_at) }}</template>
        </el-table-column>
        <el-table-column :label="t('auth.apiTokenLastUsed')" width="170">
          <template #default="{ row }">{{ row.last_used_at ? formatTime(row.last_used_at) : '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('common.action')" width="90" fixed="right">
          <template #default="{ row }">
            <el-button v-if="!row.revoked_at" link type="danger" @click="handleRevokeApiToken(row)">{{ t('auth.apiTokenRevoke') }}</el-button>
            <span v-else>-</span>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-divider content-position="left">{{ t('auth.mcpApprovals') }}</el-divider>
    <div style="font-size:12px;color:#909399;line-height:1.6;margin-bottom:10px">
      {{ t('auth.mcpApprovalsHint') }}
    </div>
    <el-alert v-if="createdApprovalCode" type="success" :closable="false" show-icon style="margin-bottom:14px">
      <template #title>{{ t('auth.mcpApprovalCreatedTitle') }}</template>
      <div style="display:flex;gap:8px;align-items:center;margin-top:8px;flex-wrap:wrap">
        <el-input :model-value="createdApprovalCode" readonly style="flex:1;min-width:240px;font-family:monospace">
          <template #append>
            <el-button @click="copyCreatedApproval">{{ t('common.copy') }}</el-button>
          </template>
        </el-input>
        <el-button @click="dismissCreatedApproval">{{ t('auth.apiTokenSaved') }}</el-button>
      </div>
      <div style="font-size:12px;color:#e6a23c;margin-top:6px">{{ t('auth.mcpApprovalCreatedHint') }}</div>
    </el-alert>
    <el-form :inline="true" @submit.prevent>
      <el-form-item :label="t('auth.mcpApprovalOperation')">
        <el-select v-model="approvalForm.operation" style="width:250px" :placeholder="t('auth.mcpApprovalOperation')">
          <el-option v-for="op in mcpBGradeOptions" :key="op.id" :label="t(op.labelKey)" :value="op.id" />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('auth.mcpApprovalTargetId')">
        <el-input-number v-model="approvalForm.target_id" :min="0" :step="1" style="width:120px" />
      </el-form-item>
      <el-form-item :label="t('auth.mcpApprovalDigest')">
        <el-input v-model="approvalForm.digest" maxlength="64" style="width:300px;font-family:monospace" :placeholder="t('auth.mcpApprovalDigestPlaceholder')" />
      </el-form-item>
      <el-form-item :label="t('auth.mcpApprovalTtl')">
        <el-input-number v-model="approvalForm.ttl_minutes" :min="5" :max="60" :step="5" style="width:110px" />
      </el-form-item>
      <el-form-item :label="t('auth.mcpApprovalRemark')">
        <el-input v-model="approvalForm.remark" maxlength="200" style="width:160px" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :loading="approvalCreating" :disabled="!approvalForm.operation || approvalForm.digest.length !== 64" @click="handleCreateMCPApproval">{{ t('auth.mcpApprovalCreate') }}</el-button>
      </el-form-item>
    </el-form>
    <div class="table-scroll">
      <el-table :data="approvalList" v-loading="approvalLoading" style="width:100%" :empty-text="t('auth.mcpApprovalEmpty')">
        <el-table-column :label="t('auth.mcpApprovalOperation')" min-width="180">
          <template #default="{ row }">{{ apiTokenOperationLabel(row.operation_id) }}</template>
        </el-table-column>
        <el-table-column :label="t('auth.mcpApprovalTargetId')" width="90">
          <template #default="{ row }">{{ row.target_id || '-' }}</template>
        </el-table-column>
        <el-table-column label="digest" min-width="150">
          <template #default="{ row }">
            <span style="font-family:monospace;font-size:12px">{{ (row.digest || '').slice(0, 16) }}…</span>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.status')" width="95">
          <template #default="{ row }">
            <el-tag size="small" :type="approvalStatusType(row)">{{ approvalStatusLabel(row) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('auth.mcpApprovalExpiresAt')" width="165">
          <template #default="{ row }">{{ formatTime(row.expires_at) }}</template>
        </el-table-column>
        <el-table-column :label="t('auth.mcpApprovalUsedAt')" width="165">
          <template #default="{ row }">{{ row.used_at ? formatTime(row.used_at) : '-' }}</template>
        </el-table-column>
        <el-table-column :label="t('common.action')" width="90" fixed="right">
          <template #default="{ row }">
            <el-button v-if="!row.used_at && !row.revoked_at" link type="danger" @click="handleRevokeMCPApproval(row)">{{ t('auth.apiTokenRevoke') }}</el-button>
            <span v-else>-</span>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </el-dialog>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../store/auth'
import LangFlag from '../components/LangFlag.vue'
import { setLocale, availableLocales } from '../locales'
import { useTheme } from '../composables/useTheme'
import { hasRole, ROLE_RANK } from '../utils/permission'
import QRCode from 'qrcode'
import { getPasskeyStatus, listPasskeys, deletePasskey, passkeyRegisterBegin, passkeyRegisterFinish } from '../api/passkey'
import { listAPITokens, createAPIToken, revokeAPIToken, listMCPApprovals, createMCPApproval, revokeMCPApproval } from '../api/apitoken'
import {
  twofaStatus as apiTwofaStatus,
  twofaSetup as apiTwofaSetup,
  twofaEnable as apiTwofaEnable,
  twofaDisable as apiTwofaDisable,
  twofaRegenerateRecovery as apiTwofaRegenerate,
} from '../api/twofa'
import { createCredential, hasWebAuthn } from '../utils/webauthn'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

// 点击「当前所在」的菜单项时路由不变，Vue Router 不会重建页面，页面数据会一直
// 停留在打开时的状态（要 F5 才能看到后台已更新的数据）。这里手动递增 epoch
// 强制重建一次，等价于「刷新当前页面」。
const pageEpoch = ref(0)
function onMenuSelect(index) {
  if (index === route.path) pageEpoch.value++
}

// 节点详情页的路由只改 :id 时，Vue Router 会复用同一个组件实例，而
// NodeServerDetail 的 serverId 是 setup 时读取的常量 → 会继续用上一个节点的
// ID 查询（远程节点页面串出本地面板的代理状态）。这里按 name+id 强制重建；
// 仅 query 变化（tab 切换）不重建。
const viewKey = computed(() => {
  if (route.name === 'NodeServerDetail') return `${route.name}:${route.params.id}:${pageEpoch.value}`
  return `${route.name || route.path}:${pageEpoch.value}`
})

const currentLocale = computed(() => availableLocales.find(l => l.code === locale.value) || null)
const currentLocaleName = computed(() => {
  const found = currentLocale.value
  return found ? found.name : locale.value
})

const { theme, setTheme } = useTheme()
const themeLabel = computed(() => {
  if (theme.value === 'light') return t('common.themeLight')
  if (theme.value === 'dark') return t('common.themeDark')
  return t('common.themeSystem')
})
const themeIcon = computed(() => {
  if (theme.value === 'light') return 'Sunny'
  if (theme.value === 'dark') return 'Moon'
  return 'Monitor'
})

// 挂载时预取 2FA 状态，供下拉菜单动态显示「开启/关闭 2FA」。
// 移动端适配：≤768px 视为手机，侧栏改抽屉。
const isMobile = ref(window.innerWidth <= 768)
const drawerOpen = ref(false)
const onViewportResize = () => {
  isMobile.value = window.innerWidth <= 768
  if (!isMobile.value) drawerOpen.value = false
}
onMounted(() => {
  loadTwofaStatus()
  window.addEventListener('resize', onViewportResize)
})
onBeforeUnmount(() => { window.removeEventListener('resize', onViewportResize) })

// `role` is the minimum role required to see the menu entry (fail-closed:
// entries without a role default to admin so ordinary operators/viewers don't
// see management surfaces).
const allMenuItems = [
  { path: '/dashboard', title: 'menu.dashboard', icon: 'Odometer', role: 'operator' },
  { path: '/node-servers', title: 'menu.nodeServers', icon: 'Cpu', role: 'admin' },
  { path: '/chain-proxy', title: 'menu.chainProxy', icon: 'Share', role: 'admin' },
  { path: '/online-users', title: 'menu.onlineUsers', icon: 'Connection', role: 'operator' },
  { path: '/services', title: 'menu.services', icon: 'Monitor', role: 'operator' },
  { path: '/subscriptions', title: 'menu.subscriptions', icon: 'Link', role: 'operator' },
  { path: '/plans', title: 'menu.planManagement', icon: 'Tickets', role: 'operator' },
  { path: '/charge', title: 'menu.chargeManagement', icon: 'Wallet', role: 'admin' },
  { path: '/tickets', title: 'menu.ticketManagement', icon: 'ChatDotRound', role: 'operator' },
  { path: '/client-ext', title: 'menu.clientExtManagement', icon: 'Grid', role: 'admin' },
  { path: '/clients', title: 'menu.clients', icon: 'User', role: 'operator' },
  { path: '/certificates', title: 'menu.certificates', icon: 'Lock', role: 'admin' },
  { path: '/traffic-quota', title: 'menu.trafficQuota', icon: 'DataLine', role: 'admin' },
  { path: '/users', title: 'menu.users', icon: 'User', role: 'admin' },
  { path: '/log-manage', title: 'menu.logManage', icon: 'Document', role: 'admin' },
  { path: '/portal', title: 'menu.portalManagement', icon: 'Monitor', role: 'admin' },
  { path: '/legal-documents', title: 'menu.legalDocuments', icon: 'Document', role: 'admin' },
  { path: '/settings', title: 'menu.settings', icon: 'Setting', role: 'admin' },
  { path: '/db-stats', title: 'menu.dbStats', icon: 'DataAnalysis', role: 'admin' },
  { path: '/audit', title: 'menu.audit', icon: 'Bell', role: 'admin' },
  { path: '/runtime', title: 'menu.runtimeConfig', icon: 'Switch', role: 'admin' },
]

const menuItems = computed(() =>
  allMenuItems.filter(item => hasRole(item.role, authStore.role))
)

const pwdVisible = ref(false)
const pwdSaving = ref(false)
const pwdForm = ref({ old_password: '', new_password: '' })

// Passkey 管理状态
const passkeyVisible = ref(false)
const passkeyList = ref([])
const passkeyPageAvailable = ref(false)
const passkeyRegistering = ref(false)

// 2FA（双步验证）管理状态
const twofaVisible = ref(false)
const twofaStatus = ref({ enabled: false, recovery_codes: 0 })
const twofaStep = ref('intro') // intro → scan → recovery（绑定向导步骤）
const twofaPassword = ref('')
const twofaSecret = ref('')
const twofaOtpauth = ref('')
const twofaQrUrl = ref('')
const twofaCode = ref('')
const twofaRecovery = ref([])
const twofaBusy = ref(false)

async function openTwofaDialog() {
  twofaVisible.value = true
  twofaStep.value = 'intro'
  twofaPassword.value = ''
  twofaSecret.value = ''
  twofaOtpauth.value = ''
  twofaQrUrl.value = ''
  twofaCode.value = ''
  twofaRecovery.value = []
  await loadTwofaStatus()
}

async function loadTwofaStatus() {
  try {
    twofaStatus.value = await apiTwofaStatus()
  } catch (e) { twofaStatus.value = { enabled: false, recovery_codes: 0 } }
}

async function twofaStartSetup() {
  twofaBusy.value = true
  try {
    const res = await apiTwofaSetup(twofaPassword.value)
    twofaSecret.value = res.secret
    twofaOtpauth.value = res.otpauth_url
    twofaQrUrl.value = await QRCode.toDataURL(res.otpauth_url, { width: 200, margin: 1 })
    twofaStep.value = 'scan'
  } catch (e) { ElMessage.error(t('auth.twofaSetupFailed')) }
  finally { twofaBusy.value = false }
}

async function twofaEnable() {
  twofaBusy.value = true
  try {
    const res = await apiTwofaEnable(twofaCode.value.trim())
    twofaRecovery.value = res.recovery_codes || []
    // 保持 twofaStatus.enabled=false，让模板命中 recovery 分支展示恢复码。
    // 用户点「我已保存」关闭时会重新 loadTwofaStatus（届时显示已启用）。
    twofaStep.value = 'recovery'
  } catch (e) { ElMessage.error(t('auth.twofaVerifyFailed')) }
  finally { twofaBusy.value = false }
}

async function twofaRegenerate() {
  let value
  try {
    const r = await ElMessageBox.prompt(t('auth.twofaRegenerateHint'), t('auth.twofaManage'), {
      inputPlaceholder: t('auth.twofaPlaceholder'),
      inputValidator: (v) => (v && v.trim().length === 6) ? true : t('auth.twofaRequired'),
    })
    value = r.value
  } catch (e) { return }
  try {
    const res = await apiTwofaRegenerate(value.trim())
    twofaRecovery.value = res.recovery_codes || []
    twofaStep.value = 'recovery'
  } catch (e) { ElMessage.error(t('auth.twofaVerifyFailed')) }
}

async function twofaDisable() {
  let value
  try {
    const r = await ElMessageBox.prompt(t('auth.twofaDisableHint'), t('auth.twofaManage'), {
      inputPlaceholder: t('auth.twofaPlaceholder'),
      inputValidator: (v) => (v && v.trim().length === 6) ? true : t('auth.twofaRequired'),
    })
    value = r.value
  } catch (e) { return }
  try {
    await apiTwofaDisable(value.trim())
    ElMessage.success(t('auth.twofaDisabled'))
    twofaVisible.value = false
    await loadTwofaStatus()
  } catch (e) { ElMessage.error(t('auth.twofaVerifyFailed')) }
}

async function copyTwofaSecret() {
  try {
    await navigator.clipboard.writeText(twofaSecret.value)
    ElMessage.success(t('common.copySuccess'))
  } catch (e) { ElMessage.warning(twofaSecret.value) }
}

// 下载恢复码为本地 txt 文件（对齐 GitHub 的 github-recovery-codes.txt 体验），
// 避免手动复制遗漏。文件只在恢复码生成（启用 / 重新生成）时可用。
function downloadRecoveryCodes() {
  const codes = twofaRecovery.value
  if (!codes || codes.length === 0) return
  const lines = [
    t('auth.recoveryFileTitle'),
    t('auth.recoveryFileAccount') + ': ' + (authStore.username || ''),
    t('auth.recoveryFileGeneratedAt') + ': ' + new Date().toLocaleString(),
    '',
    t('auth.recoveryFileNote'),
    t('auth.recoveryFileUsage'),
    '',
    ...codes,
    '',
  ]
  const blob = new Blob([lines.join('\n')], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'tervion-recovery-codes.txt'
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  ElMessage.success(t('auth.twofaDownloaded'))
}

function formatTime(v) {
  if (!v) return '-'
  const d = new Date(v)
  return Number.isNaN(d.getTime()) ? String(v) : d.toLocaleString()
}

async function openPasskeyDialog() {
  passkeyVisible.value = true
  passkeyPageAvailable.value = hasWebAuthn()
  try {
    const status = await getPasskeyStatus()
    passkeyPageAvailable.value = passkeyPageAvailable.value && !!status.available
  } catch (e) { passkeyPageAvailable.value = false }
  await loadPasskeys()
}

async function loadPasskeys() {
  try {
    passkeyList.value = await listPasskeys()
  } catch (e) { passkeyList.value = [] }
}

async function handleAddPasskey() {
  if (!passkeyPageAvailable.value) return
  passkeyRegistering.value = true
  try {
    const begin = await passkeyRegisterBegin('')
    const response = await createCredential(begin.options)
    const res = await passkeyRegisterFinish(begin.session_token, response, '')
    passkeyList.value = res.credentials || []
    ElMessage.success(t('auth.passkeyRegistered'))
  } catch (e) {
    // 用户取消认证器弹窗属正常交互，不弹错误
    if (e?.name === 'NotAllowedError' || e?.code === 20) return
    ElMessage.error(t('auth.passkeyRegisterFailed'))
  } finally { passkeyRegistering.value = false }
}

async function handleDeletePasskey(row) {
  try {
    await ElMessageBox.confirm(t('auth.passkeyDeleteConfirm'), t('common.tip'), { type: 'warning' })
  } catch (e) { return }
  try {
    await deletePasskey(row.id)
    await loadPasskeys()
    ElMessage.success(t('common.deleteSuccess'))
  } catch (e) { ElMessage.error(t('common.failed')) }
}

// API 令牌管理状态
const apiTokensVisible = ref(false)
const apiTokenList = ref([])
const apiTokenLoading = ref(false)
const apiTokenCreating = ref(false)
const createdApiToken = ref('')
// 写操作白名单选项：必须与 internal/operation/catalog.go 的 writeOperations 保持一致。
const apiTokenWriteOperationOptions = [
  { id: 'client.suspend', labelKey: 'auth.apiTokenOperationSuspend', grade: 'A' },
  { id: 'client.restore', labelKey: 'auth.apiTokenOperationRestore', grade: 'A' },
  { id: 'client.reset_usage', labelKey: 'auth.apiTokenOperationResetUsage', grade: 'A' },
  { id: 'client.update', labelKey: 'auth.apiTokenOperationUpdateClient', grade: 'A' },
  { id: 'plan_template.create', labelKey: 'auth.apiTokenOperationPlanTemplateCreate', grade: 'A' },
  { id: 'plan_template.update', labelKey: 'auth.apiTokenOperationPlanTemplateUpdate', grade: 'A' },
  { id: 'traffic_pack.create', labelKey: 'auth.apiTokenOperationTrafficPackCreate', grade: 'A' },
  { id: 'traffic_pack.update', labelKey: 'auth.apiTokenOperationTrafficPackUpdate', grade: 'A' },
  { id: 'ticket.reply', labelKey: 'auth.apiTokenOperationTicketReply', grade: 'A' },
  { id: 'ticket.close', labelKey: 'auth.apiTokenOperationTicketClose', grade: 'A' },
  { id: 'system.maintenance.set', labelKey: 'auth.apiTokenOperationMaintenanceSet', grade: 'B' },
  { id: 'backup.create', labelKey: 'auth.apiTokenOperationBackupCreate', grade: 'B' },
  { id: 'certificate.renew', labelKey: 'auth.apiTokenOperationCertificateRenew', grade: 'B' },
  { id: 'geo_rules.sync_all', labelKey: 'auth.apiTokenOperationGeoSyncAll', grade: 'B' },
  { id: 'runtime.apply', labelKey: 'auth.apiTokenOperationRuntimeApply', grade: 'B' },
  { id: 'runtime.rollback', labelKey: 'auth.apiTokenOperationRuntimeRollback', grade: 'B' },
  { id: 'node.agent_update', labelKey: 'auth.apiTokenOperationNodeAgentUpdate', grade: 'B' },
]
const mcpBGradeOptions = apiTokenWriteOperationOptions.filter(o => o.grade === 'B')

// MCP B 级审批码（管理员签发，一次性、绑定 plan digest）
const approvalList = ref([])
const approvalLoading = ref(false)
const approvalCreating = ref(false)
const createdApprovalCode = ref('')
const approvalForm = ref({ operation: '', target_id: 0, digest: '', ttl_minutes: 15, remark: '' })

function approvalPending(row) {
  return !row.used_at && !row.revoked_at && row.expires_at && new Date(row.expires_at).getTime() > Date.now()
}

function approvalStatusType(row) {
  if (row.used_at) return 'success'
  if (row.revoked_at) return 'danger'
  if (!approvalPending(row)) return 'info'
  return 'warning'
}

function approvalStatusLabel(row) {
  if (row.used_at) return t('auth.mcpApprovalStatusUsed')
  if (row.revoked_at) return t('auth.mcpApprovalStatusRevoked')
  if (!approvalPending(row)) return t('auth.mcpApprovalStatusExpired')
  return t('auth.mcpApprovalStatusPending')
}

async function loadMCPApprovals() {
  approvalLoading.value = true
  try {
    const res = await listMCPApprovals()
    approvalList.value = res?.items || []
  } catch (e) {
    approvalList.value = []
  } finally {
    approvalLoading.value = false
  }
}

async function handleCreateMCPApproval() {
  if (!approvalForm.value.operation || approvalForm.value.digest.trim().length !== 64) {
    ElMessage.error(t('auth.mcpApprovalDigestRequired'))
    return
  }
  approvalCreating.value = true
  try {
    const res = await createMCPApproval({
      operation: approvalForm.value.operation,
      target_id: approvalForm.value.target_id || 0,
      digest: approvalForm.value.digest.trim().toLowerCase(),
      ttl_minutes: approvalForm.value.ttl_minutes,
      remark: approvalForm.value.remark,
    })
    createdApprovalCode.value = res?.plaintext || ''
    approvalForm.value.digest = ''
    approvalForm.value.remark = ''
    ElMessage.success(t('auth.mcpApprovalCreatedMsg'))
    await loadMCPApprovals()
  } catch (e) {
    // 错误提示由 axios 拦截器统一处理
  } finally {
    approvalCreating.value = false
  }
}

async function copyCreatedApproval() {
  try {
    await navigator.clipboard.writeText(createdApprovalCode.value)
    ElMessage.success(t('common.copySuccess'))
  } catch (e) {
    ElMessage.warning(createdApprovalCode.value)
  }
}

function dismissCreatedApproval() {
  createdApprovalCode.value = ''
}

async function handleRevokeMCPApproval(row) {
  try {
    await ElMessageBox.confirm(t('auth.mcpApprovalRevokeConfirm', { op: apiTokenOperationLabel(row.operation_id) }), t('common.tip'), { type: 'warning' })
  } catch (e) {
    return
  }
  try {
    await revokeMCPApproval(row.id)
    ElMessage.success(t('auth.mcpApprovalRevokedMsg'))
    await loadMCPApprovals()
  } catch (e) {
    ElMessage.error(t('common.failed'))
  }
}
const apiTokenForm = ref({ name: '', scope: 'read', role: 'viewer', expires_in_days: 90, operation_allowlist: [], unrestricted_writes: false })
const apiTokenRoleOptions = computed(() => {
  const curRank = ROLE_RANK[authStore.role] || 0
  return ['viewer', 'operator', 'admin', 'super_admin'].filter(r => ROLE_RANK[r] <= curRank)
})

function apiTokenOperationLabel(id) {
  const opt = apiTokenWriteOperationOptions.find(o => o.id === id)
  return opt ? t(opt.labelKey) : id
}

function roleI18nKey(role) {
  return ({ super_admin: 'superAdmin', admin: 'admin', operator: 'operator', viewer: 'viewer' })[role] || 'viewer'
}

async function openApiTokensDialog() {
  apiTokensVisible.value = true
  createdApiToken.value = ''
  createdApprovalCode.value = ''
  apiTokenForm.value = { name: '', scope: 'read', role: 'viewer', expires_in_days: 90, operation_allowlist: [], unrestricted_writes: false }
  approvalForm.value = { operation: '', target_id: 0, digest: '', ttl_minutes: 15, remark: '' }
  await loadApiTokens()
  await loadMCPApprovals()
}

async function loadApiTokens() {
  apiTokenLoading.value = true
  try {
    const res = await listAPITokens()
    apiTokenList.value = res?.items || []
  } catch (e) {
    apiTokenList.value = []
  } finally {
    apiTokenLoading.value = false
  }
}

async function handleCreateApiToken() {
  const name = apiTokenForm.value.name.trim()
  if (!name) {
    ElMessage.error(t('auth.apiTokenNameRequired'))
    return
  }
  apiTokenCreating.value = true
  try {
    const scope = apiTokenForm.value.scope
    const unrestrictedWrites = scope === 'write' && apiTokenForm.value.unrestricted_writes === true
    const operationAllowlist = scope === 'write' && !unrestrictedWrites ? [...(apiTokenForm.value.operation_allowlist || [])] : []
    const res = await createAPIToken({
      name,
      scope,
      role: apiTokenForm.value.role,
      expires_in_days: apiTokenForm.value.expires_in_days,
      operation_allowlist: operationAllowlist,
      unrestricted_writes: unrestrictedWrites,
    })
    createdApiToken.value = res?.plaintext || ''
    apiTokenForm.value.name = ''
    apiTokenForm.value.operation_allowlist = []
    apiTokenForm.value.unrestricted_writes = false
    ElMessage.success(t('auth.apiTokenCreatedMsg'))
    await loadApiTokens()
  } catch (e) {
    // 错误提示由 axios 拦截器统一处理
  } finally {
    apiTokenCreating.value = false
  }
}

async function copyApiToken() {
  try {
    await navigator.clipboard.writeText(createdApiToken.value)
    ElMessage.success(t('common.copySuccess'))
  } catch (e) {
    ElMessage.warning(createdApiToken.value)
  }
}

function dismissCreatedToken() {
  createdApiToken.value = ''
}

async function handleRevokeApiToken(row) {
  try {
    await ElMessageBox.confirm(t('auth.apiTokenRevokeConfirm', { name: row.name }), t('common.tip'), { type: 'warning' })
  } catch (e) {
    return
  }
  try {
    await revokeAPIToken(row.id)
    ElMessage.success(t('auth.apiTokenRevokedMsg'))
    await loadApiTokens()
  } catch (e) {
    ElMessage.error(t('common.failed'))
  }
}

function apiTokenExpiredAt(row) {
  return row.expires_at && new Date(row.expires_at).getTime() <= Date.now()
}

function apiTokenStatusType(row) {
  if (row.revoked_at) return 'danger'
  if (apiTokenExpiredAt(row)) return 'info'
  return 'success'
}

function apiTokenStatusLabel(row) {
  if (row.revoked_at) return t('auth.apiTokenRevoked')
  if (apiTokenExpiredAt(row)) return t('auth.apiTokenExpired')
  return t('auth.apiTokenActive')
}

function changeLocale(code) { setLocale(code) }
function handleCommand(cmd) {
  if (cmd === 'logout') {
    authStore.logout()
    router.push('/login')
  } else if (cmd === 'password') {
    pwdForm.value = { old_password: '', new_password: '' }
    pwdVisible.value = true
  } else if (cmd === 'passkey') {
    openPasskeyDialog()
  } else if (cmd === 'twofa') {
    openTwofaDialog()
  } else if (cmd === 'apitokens') {
    openApiTokensDialog()
  }
}

async function handleChangePassword() {
  if (!pwdForm.value.old_password || !pwdForm.value.new_password) {
    ElMessage.error(t('auth.invalidCredentials'))
    return
  }
  pwdSaving.value = true
  try {
    await authStore.changePassword(pwdForm.value.old_password, pwdForm.value.new_password)
    ElMessage.success(t('auth.passwordChanged'))
    pwdVisible.value = false
  } catch (e) { ElMessage.error(t('common.failed')) } finally { pwdSaving.value = false }
}
</script>

<style scoped>.el-menu { border-right:none; }</style>
