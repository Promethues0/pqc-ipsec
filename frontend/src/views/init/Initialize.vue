<template>
  <div class="init-page">
    <div class="brand"><span class="brand-mark">ZL</span><span class="brand-text">烛龙 IPSEC VPN 网关 · 初始化</span></div>
    <div class="init-card">
      <a-steps :current="step" class="steps">
        <a-step description="系统/安全/审计 三员">三员初始化</a-step>
        <a-step description="生成 SM2 设备密钥">密钥初始化</a-step>
        <a-step description="三员分片备份">密钥备份</a-step>
        <a-step description="完成">完成</a-step>
      </a-steps>

      <!-- Step 1: 三员 -->
      <div v-if="step === 1" class="step-body">
        <a-tabs v-model:active-key="officer">
          <a-tab-pane v-for="o in officers" :key="o.key" :title="o.title">
            <a-form :model="o.data" layout="vertical">
              <a-form-item label="用户名" required><a-input v-model="o.data.user" :placeholder="`请输入${o.title}用户名`" /></a-form-item>
              <a-form-item label="密码" required><a-input-password v-model="o.data.pwd" placeholder="请设置密码" /></a-form-item>
              <a-form-item label="确认密码" required><a-input-password v-model="o.data.pwd2" placeholder="请再次输入密码" /></a-form-item>
              <a-alert>{{ o.tip }}</a-alert>
            </a-form>
          </a-tab-pane>
        </a-tabs>
      </div>

      <!-- Step 2: 密钥初始化 -->
      <div v-else-if="step === 2" class="step-body center">
        <div class="key-icon"><icon-safe /></div>
        <div class="key-text">将生成设备 SM2 根密钥对（国密 SM2/SM3/SM4）</div>
        <a-form :model="keyForm" layout="vertical" style="max-width: 360px; margin: 16px auto 0">
          <a-form-item label="密钥算法"><a-select v-model="keyForm.alg"><a-option value="sm2">SM2 (推荐)</a-option><a-option value="rsa">RSA-2048</a-option></a-select></a-form-item>
          <a-form-item label="设备 PIN 码" required><a-input-password v-model="keyForm.pin" placeholder="请设置密钥保护 PIN" /></a-form-item>
        </a-form>
        <a-button type="primary" :loading="generating" @click="genKey">{{ generated ? '已生成 ✓' : '生成密钥' }}</a-button>
      </div>

      <!-- Step 3: 密钥备份 -->
      <div v-else-if="step === 3" class="step-body">
        <a-alert type="warning" style="margin-bottom: 16px">密钥分为 3 份，分别由系统管理员 / 安全员 / 审计员各自保管，恢复时需任意 2 份。</a-alert>
        <a-table :data="shares" :pagination="false" row-key="id">
          <template #columns>
            <a-table-column title="分片" data-index="name" :width="160" />
            <a-table-column title="保管人" data-index="owner" />
            <a-table-column title="分片指纹" data-index="fp" />
            <a-table-column title="操作" :width="120"><template #cell="{ record }"><span class="text-link" @click="download(record)">下载</span></template></a-table-column>
          </template>
        </a-table>
      </div>

      <!-- Step 4: 完成 -->
      <div v-else class="step-body center">
        <icon-check-circle-fill style="font-size: 56px; color: #00b42a" />
        <div class="done-title">初始化完成</div>
        <div class="done-desc">三员账号已创建，SM2 设备密钥已生成并完成分片备份。</div>
      </div>

      <div class="step-foot">
        <a-button v-if="step > 1 && step < 4" @click="step--">上一步</a-button>
        <a-button v-if="step < 3" type="primary" @click="next">下一步</a-button>
        <a-button v-else-if="step === 3" type="primary" @click="step = 4">完成备份</a-button>
        <a-button v-else type="primary" @click="goLogin">前往登录</a-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'

const router = useRouter()
const step = ref(1)
const officer = ref('sys')
const officers = reactive([
  { key: 'sys', title: '系统管理员', tip: '负责设备配置、网络与运维。', data: { user: 'sysadmin', pwd: '', pwd2: '' } },
  { key: 'sec', title: '安全管理员', tip: '负责密码策略、证书与密钥管理。', data: { user: 'secadmin', pwd: '', pwd2: '' } },
  { key: 'audit', title: '审计管理员', tip: '负责日志审计，独立于其他两员。', data: { user: 'auditor', pwd: '', pwd2: '' } },
])
const keyForm = reactive({ alg: 'sm2', pin: '' })
const generating = ref(false)
const generated = ref(false)
const shares = [
  { id: 1, name: '分片 1 / 3', owner: '系统管理员', fp: 'A1:2B:3C:…' },
  { id: 2, name: '分片 2 / 3', owner: '安全管理员', fp: 'D4:5E:6F:…' },
  { id: 3, name: '分片 3 / 3', owner: '审计管理员', fp: '78:9A:BC:…' },
]

function next() {
  if (step.value === 1) {
    const bad = officers.find((o) => !o.data.user || !o.data.pwd || o.data.pwd !== o.data.pwd2)
    if (bad) { officer.value = bad.key; return Message.warning(`请完善${bad.title}信息且两次密码一致`) }
  }
  if (step.value === 2 && !generated.value) return Message.warning('请先生成设备密钥')
  step.value++
}
let genTimer = null
function genKey() {
  if (!keyForm.pin) return Message.warning('请设置 PIN 码')
  generating.value = true
  genTimer = setTimeout(() => { generating.value = false; generated.value = true; Message.success('SM2 设备密钥已生成') }, 900)
}
function download(r) { Message.success('已下载 ' + r.name) }
function goLogin() { router.replace('/login') }
onUnmounted(() => { if (genTimer) clearTimeout(genTimer) })
</script>

<style scoped>
.init-page { min-height: 100vh; background: radial-gradient(120% 120% at 20% 30%, #3a2a1f 0%, #251d16 45%, #17120e 100%); display: flex; align-items: center; justify-content: center; padding: 60px 20px; }
.brand { position: absolute; top: 22px; left: 28px; display: flex; align-items: center; gap: 10px; }
.brand-mark { font-weight: 800; font-size: 22px; letter-spacing: -0.02em; background: linear-gradient(180deg, #f09d72, #db855c); -webkit-background-clip: text; background-clip: text; color: transparent; }
.brand-text { color: #f3e3d8; font-size: 18px; font-weight: 600; }
.init-card { width: 760px; max-width: 100%; background: #fff; border-radius: 12px; padding: 32px 36px; box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3); }
.steps { margin-bottom: 28px; }
.step-body { min-height: 280px; }
.step-body.center { text-align: center; padding-top: 24px; }
.key-icon { width: 88px; height: 88px; margin: 0 auto 16px; border-radius: 22px; background: linear-gradient(160deg, #db855c, #b4552d); color: #ffe8db; font-size: 46px; display: flex; align-items: center; justify-content: center; }
.key-text { color: #4e5969; }
.done-title { font-size: 20px; font-weight: 600; margin-top: 14px; }
.done-desc { color: #86909c; margin-top: 8px; }
.step-foot { display: flex; justify-content: flex-end; gap: 12px; margin-top: 24px; }
</style>
