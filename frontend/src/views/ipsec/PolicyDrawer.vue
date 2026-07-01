<template>
  <a-drawer
    :visible="visible"
    :width="520"
    :title="step === 1 ? '新建策略' : 'IKE / IPSEC 参数配置'"
    :footer="true"
    @cancel="close"
    @close="close"
  >
    <!-- Step 1: 基础 + 认证方式 -->
    <a-form v-show="step === 1" :model="form" layout="vertical">
      <a-form-item label="状态"><a-switch v-model="form.enabled" /></a-form-item>
      <a-form-item label="策略名称" required><a-input v-model="form.name" placeholder="字母数字 . _ -，≤64" /></a-form-item>
      <a-form-item label="本端地址" required><a-input v-model="form.localAddr" placeholder="本端公网 IP" /></a-form-item>
      <a-form-item label="对端地址" required>
        <a-input v-model="form.peerAddr" placeholder="对端公网 IP" :disabled="form.peerIsFqdn" />
        <a-checkbox v-model="form.peerIsFqdn" style="margin-top:6px">对端为动态地址/域名（凭对端ID识别）</a-checkbox>
      </a-form-item>

      <a-form-item label="认证方式">
        <a-radio-group v-model="form.auth">
          <a-radio value="psk">预共享密钥</a-radio>
          <a-radio value="rsa">数字证书(RSA)</a-radio>
          <a-radio value="sm2">数字证书(SM2)</a-radio>
        </a-radio-group>
      </a-form-item>
      <a-form-item v-if="form.auth === 'psk'" label="预共享密钥" required>
        <a-input-password v-model="form.psk" placeholder="请输入预共享密钥" />
      </a-form-item>
      <template v-else>
        <a-form-item :label="form.auth === 'rsa' ? '本端证书(RSA)' : '本端证书(SM2)'" required>
          <a-input v-model="form.localCert" placeholder="本端证书文件名，如 gw-a.crt" />
        </a-form-item>
        <a-form-item label="CA 证书"><a-input v-model="form.caCert" placeholder="CA 信任锚文件名，如 ca.crt" /></a-form-item>
      </template>

      <a-form-item label="本端ID">
        <a-input-group class="id-group">
          <a-select v-model="form.localIdType" :style="{ width: '130px' }"><a-option value="ip">IP地址</a-option><a-option value="dn">数字证书主题</a-option></a-select>
          <a-input v-model="form.localId" placeholder="请输入本端ID" />
        </a-input-group>
      </a-form-item>
      <a-form-item label="对端ID">
        <a-input-group class="id-group">
          <a-select v-model="form.peerIdType" :style="{ width: '130px' }"><a-option value="ip">IP地址</a-option><a-option value="dn">数字证书主题</a-option></a-select>
          <a-input v-model="form.peerId" placeholder="请输入对端ID" />
        </a-input-group>
      </a-form-item>

      <a-form-item>
        <template #label>待加密数据流
          <a-tooltip content="单个IP或子网，例：192.168.10.0/24"><icon-info-circle style="margin-left:4px;color:#86909c" /></a-tooltip>
        </template>
        <div class="ts-row">
          <div class="ts-col"><div class="ts-label">源地址 <i>*</i></div><a-input v-model="form.srcTs" placeholder="本端网段" /></div>
          <div class="ts-col"><div class="ts-label">目的地址 <i>*</i></div><a-input v-model="form.dstTs" placeholder="对端网段" /></div>
        </div>
      </a-form-item>
    </a-form>

    <!-- Step 2: IKE / IPSEC / PQC / DPD -->
    <div v-show="step === 2">
      <div class="sec-title">阶段一 · IKE 参数</div>
      <a-form :model="form" layout="vertical">
        <a-form-item label="IKE版本">
          <a-radio-group v-model="form.ikeVersion">
            <a-radio value="V1" :disabled="form.pqEnable">V1</a-radio>
            <a-radio value="V2">V2</a-radio>
          </a-radio-group>
        </a-form-item>
        <a-form-item label="协商模式" v-if="form.ikeVersion === 'V1'">
          <a-radio-group v-model="form.ikeMode"><a-radio value="main">主模式</a-radio><a-radio value="aggressive">野蛮模式</a-radio></a-radio-group>
        </a-form-item>
        <a-form-item>
          <template #label>
            <div class="label-row">
              <span><i class="req">*</i>算法套件<span class="hint">穷举可配</span></span>
              <span class="preset-group">
                <button type="button" class="preset-chip" @click="presetGM">国密套件</button>
                <button type="button" class="preset-chip" @click="presetAES">AES 套件</button>
              </span>
            </div>
          </template>
          <table class="algo-table">
            <thead><tr><th>加密</th><th>认证</th><th>PRF</th><th>DH 组</th></tr></thead>
            <tbody><tr>
              <td><a-select v-model="form.ikeEnc" size="small"><a-option v-for="a in ENC" :key="a" :value="a">{{ a }}</a-option></a-select></td>
              <td><a-select v-model="form.ikeAuth" size="small"><a-option v-for="a in INTEG" :key="a" :value="a">{{ a }}</a-option></a-select></td>
              <td><a-select v-model="form.ikePrf" size="small"><a-option value="">默认</a-option><a-option v-for="a in INTEG" :key="a" :value="a">{{ a }}</a-option></a-select></td>
              <td><a-select v-model="form.dhGroup" size="small"><a-option v-for="d in DH" :key="d.v" :value="d.v">{{ d.l }}</a-option></a-select></td>
            </tr></tbody>
          </table>
        </a-form-item>
        <a-form-item>
          <template #label>密钥周期 <span class="hint">120-86400 秒，超时重协商</span></template>
          <a-input v-model="form.ikeLifetime"><template #append>秒</template></a-input>
        </a-form-item>
      </a-form>

      <!-- 后量子 PQC -->
      <div class="sec-title">后量子（PQC）· 抗量子密钥交换</div>
      <a-form :model="form" layout="vertical">
        <a-form-item label="启用抗量子密钥交换">
          <a-switch v-model="form.pqEnable" @change="onPqToggle" />
          <span class="hint">RFC 9370 混合：经典 DH + ML-KEM，仅 IKE 协商，ESP 吞吐不变</span>
        </a-form-item>
        <a-form-item v-if="form.pqEnable" label="ML-KEM 强度（FIPS 203）">
          <a-select v-model="form.pqcGroup" :style="{ width: '260px' }">
            <a-option v-for="m in MLKEM" :key="m.v" :value="m.v">{{ m.l }}</a-option>
          </a-select>
          <div class="hint" style="margin-top:6px">恒为「经典+PQC 混合」，不提供纯 PQC；启用后强制 IKEv2。</div>
        </a-form-item>
      </a-form>

      <div class="sec-title">阶段二 · IPSEC / ESP 参数</div>
      <a-form :model="form" layout="vertical">
        <a-form-item label="封装模式"><a-radio-group v-model="form.espMode"><a-radio value="tunnel">隧道模式</a-radio><a-radio value="transport">传输模式</a-radio></a-radio-group></a-form-item>
        <a-form-item label="安全协议"><a-radio-group v-model="form.proto"><a-radio value="ESP">ESP</a-radio><a-radio value="ESP+AH">ESP+AH</a-radio></a-radio-group></a-form-item>
        <a-form-item label="ESP 算法" required>
          <table class="algo-table">
            <thead><tr><th>加密</th><th>认证</th><th>操作</th></tr></thead>
            <tbody><tr>
              <td><a-select v-model="form.espEnc" size="small"><a-option v-for="a in ENC" :key="a" :value="a">{{ a }}</a-option></a-select></td>
              <td><a-select v-model="form.espAuth" size="small"><a-option v-for="a in INTEG" :key="a" :value="a">{{ a }}</a-option></a-select></td>
              <td><span class="text-link" @click="resetEsp">重置</span></td>
            </tr></tbody>
          </table>
        </a-form-item>
        <a-form-item label="PFS（完美前向保密）"><a-switch v-model="form.pfs" /></a-form-item>
        <a-form-item v-if="form.pfs" label="PFS DH 组">
          <a-select v-model="form.pfsGroup" :style="{ width: '200px' }"><a-option value="">同阶段一</a-option><a-option v-for="d in DH" :key="d.v" :value="d.v">{{ d.l }}</a-option></a-select>
        </a-form-item>
        <a-form-item>
          <template #label>密钥周期 <span class="hint">120-86400 秒</span></template>
          <a-input v-model="form.espLifetime"><template #append>秒</template></a-input>
        </a-form-item>
      </a-form>

      <!-- 高级 -->
      <a-collapse :bordered="false" style="margin-bottom:14px">
        <a-collapse-item header="高级选项（NAT-T / 抗重放 / 协议限定 / DPD）" key="adv">
          <a-form :model="form" layout="vertical">
            <a-form-item label="NAT-T 穿越"><a-switch v-model="form.natt" /><span class="hint">内网前置/动态地址接入强制 UDP 4500</span></a-form-item>
            <a-form-item label="抗重放窗口"><a-input-number v-model="form.replayWindow" :min="0" :max="4096" placeholder="0=默认" :style="{width:'180px'}" /></a-form-item>
            <a-form-item label="流量协议限定"><a-select v-model="form.tsProto" :style="{width:'180px'}"><a-option value="">不限</a-option><a-option value="tcp">tcp</a-option><a-option value="udp">udp</a-option><a-option value="icmp">icmp</a-option></a-select></a-form-item>
            <a-form-item><template #label>DPD 检测间隔 <span class="hint">秒，0=关</span></template><a-input v-model="form.dpdDelay"><template #append>秒</template></a-input></a-form-item>
            <a-form-item><template #label>DPD 超时 <span class="hint">秒，仅 V1</span></template><a-input v-model="form.dpdTimeout" :disabled="form.ikeVersion !== 'V1'"><template #append>秒</template></a-input></a-form-item>
            <a-form-item label="DPD 执行动作"><a-radio-group v-model="form.dpdAction"><a-radio value="hold">保持</a-radio><a-radio value="restart">重协商</a-radio><a-radio value="clear">清除</a-radio></a-radio-group></a-form-item>
          </a-form>
        </a-collapse-item>
      </a-collapse>

      <!-- 提议串实时预览 -->
      <div class="preview">
        <div class="preview-row"><span>IKE 提议</span><code>{{ ikePreview }}</code></div>
        <div class="preview-row"><span>ESP 提议</span><code>{{ espPreview }}</code></div>
      </div>
    </div>

    <template #footer>
      <a-button @click="close">取消</a-button>
      <a-button v-if="step === 2" @click="step = 1">上一步</a-button>
      <a-button v-if="step === 1" type="primary" @click="step = 2">下一步</a-button>
      <a-button v-else type="primary" @click="submit">完成</a-button>
    </template>
  </a-drawer>
</template>

<script setup>
import { reactive, ref, computed, watch } from 'vue'
import { Message } from '@arco-design/web-vue'

const props = defineProps({ visible: Boolean })
const emit = defineEmits(['update:visible', 'saved'])

const ENC = ['SM4', 'AES128', 'AES192', 'AES256', '3DES', 'DES']
const INTEG = ['SM3', 'SHA1', 'SHA256', 'SHA384', 'SHA512', 'MD5']
const DH = [
  { v: '1', l: '1 (modp768)' }, { v: '2', l: '2 (modp1024)' }, { v: '5', l: '5 (modp1536)' },
  { v: '14', l: '14 (modp2048)' }, { v: '15', l: '15 (modp3072)' }, { v: '16', l: '16 (modp4096)' },
  { v: '17', l: '17 (modp6144)' }, { v: '18', l: '18 (modp8192)' },
  { v: '19', l: '19 (ecp256)' }, { v: '20', l: '20 (ecp384)' }, { v: '21', l: '21 (ecp521)' },
]
const MLKEM = [
  { v: 'mlkem512', l: 'ML-KEM-512（安全等级 L1）' },
  { v: 'mlkem768', l: 'ML-KEM-768（L3，推荐）' },
  { v: 'mlkem1024', l: 'ML-KEM-1024（L5）' },
]

const step = ref(1)
function defaults() {
  return {
    enabled: true, name: '', localAddr: '', peerAddr: '', peerIsFqdn: false,
    auth: 'sm2', psk: '', localCert: '', caCert: '',
    localIdType: 'ip', localId: '', peerIdType: 'ip', peerId: '',
    srcTs: '', dstTs: '',
    ikeVersion: 'V2', ikeMode: 'main', ikeEnc: 'SM4', ikeAuth: 'SM3', ikePrf: '', dhGroup: '19', ikeLifetime: '28800',
    pqEnable: false, pqcGroup: 'mlkem768',
    espMode: 'tunnel', proto: 'ESP', espEnc: 'SM4', espAuth: 'SM3', pfs: true, pfsGroup: '', espLifetime: '3600',
    natt: false, replayWindow: 0, tsProto: '', dpdDelay: '30', dpdTimeout: '120', dpdAction: 'hold',
  }
}
const form = reactive(defaults())
watch(() => props.visible, (v) => { if (v) { Object.assign(form, defaults()); step.value = 1 } })

// 令牌映射（与后端 vici.go 一致），用于提议串预览
const encT = { SM4: 'sm4', AES128: 'aes128', AES192: 'aes192', AES256: 'aes256', '3DES': '3des', DES: 'des' }
const intT = { SM3: 'sm3', SHA1: 'sha1', SHA256: 'sha256', SHA384: 'sha384', SHA512: 'sha512', MD5: 'md5' }
const prfT = { SM3: 'prfsm3', SHA1: 'prfsha1', SHA256: 'prfsha256', SHA384: 'prfsha384', SHA512: 'prfsha512', MD5: 'prfmd5' }
const dhT = { 1: 'modp768', 2: 'modp1024', 5: 'modp1536', 14: 'modp2048', 15: 'modp3072', 16: 'modp4096', 17: 'modp6144', 18: 'modp8192', 19: 'ecp256', 20: 'ecp384', 21: 'ecp521' }

const ikePreview = computed(() => {
  const p = [encT[form.ikeEnc] || '?', intT[form.ikeAuth] || '?']
  if (form.ikePrf) p.push(prfT[form.ikePrf])
  p.push(dhT[form.dhGroup] || 'modp2048')
  if (form.pqEnable && form.pqcGroup) p.push('ke1_' + form.pqcGroup)
  return p.join('-')
})
const espPreview = computed(() => {
  const p = [encT[form.espEnc] || '?', intT[form.espAuth] || '?']
  if (form.pfs) { p.push(dhT[form.pfsGroup || form.dhGroup] || 'modp2048'); if (form.pqEnable && form.pqcGroup) p.push('ke1_' + form.pqcGroup) }
  return p.join('-')
})

function onPqToggle(v) { if (v) form.ikeVersion = 'V2' }
function presetGM() { form.ikeEnc = 'SM4'; form.ikeAuth = 'SM3'; form.ikePrf = 'SM3'; form.dhGroup = '19'; form.espEnc = 'SM4'; form.espAuth = 'SM3' }
function presetAES() { form.ikeEnc = 'AES256'; form.ikeAuth = 'SHA384'; form.ikePrf = 'SHA384'; form.dhGroup = '20'; form.espEnc = 'AES256'; form.espAuth = 'SHA256' }
function resetEsp() { form.espEnc = 'SM4'; form.espAuth = 'SM3' }
function close() { emit('update:visible', false) }

function submit() {
  if (!form.name) { step.value = 1; return Message.warning('请输入策略名称') }
  if (form.pqEnable && form.ikeVersion === 'V1') return Message.warning('后量子密钥交换仅支持 IKEv2')
  const p = {
    ...form,
    pqcGroup: form.pqEnable ? form.pqcGroup : '',
    replayWindow: Number(form.replayWindow) || 0,
  }
  delete p.pqEnable; delete p.localIdType; delete p.peerIdType
  emit('saved', p)
  Message.success('策略已保存（已下发 swanctl --load-all）')
  close()
}
</script>

<style scoped>
.id-group { display: flex; }
.id-group :deep(.arco-input-wrapper) { flex: 1; }
.ts-row { display: flex; gap: 12px; }
.ts-col { flex: 1; }
.ts-label { font-size: 13px; color: var(--zl-text-2, #6f6760); margin-bottom: 6px; }
.ts-label i { color: #f53f3f; font-style: normal; }

/* 分区标题：黏土橙竖条 accent + 柔和分隔线 */
.sec-title {
  display: flex; align-items: center;
  font-size: 14px; font-weight: 650; letter-spacing: 0.2px;
  color: var(--zl-text, #2b2520);
  margin: 20px 0 16px; padding-bottom: 10px;
  border-bottom: 1px solid var(--zl-line-soft, #f3eee8);
}
.sec-title::before {
  content: ''; width: 3px; height: 13px; border-radius: 2px;
  background: var(--flk-primary, #b4552d); margin-right: 8px;
}

/* 算法表标签行 + 快捷预设 chip */
.label-row { display: flex; align-items: center; justify-content: space-between; width: 100%; }
.req { color: #f53f3f; font-style: normal; margin-right: 2px; }
.preset-group { display: inline-flex; gap: 6px; }
.preset-chip {
  font-size: 12px; line-height: 1; padding: 5px 11px;
  border: 1px solid var(--zl-line, #e7d3c6); border-radius: 14px;
  background: #fff; color: var(--flk-primary, #b4552d);
  cursor: pointer; transition: background 0.15s ease, border-color 0.15s ease;
}
.preset-chip:hover { background: #f8ece4; border-color: #e3b79f; }
.preset-chip:active { background: #f2ddd0; }

.algo-table { width: 100%; border-collapse: collapse; }
.algo-table th { text-align: left; font-weight: 500; color: var(--zl-text-3, #9a8f86); font-size: 12px; padding-bottom: 6px; }
.algo-table td { padding-right: 8px; }
.algo-table td:last-child { padding-right: 0; }
.hint { font-weight: 400; color: var(--zl-text-3, #9a8f86); font-size: 12px; margin-left: 6px; }

/* 提议串实时预览 */
.preview { background: #faf4ef; border: 1px solid #eedccf; border-radius: 10px; padding: 12px 14px; }
.preview-row { display: flex; gap: 10px; align-items: baseline; font-size: 12px; margin: 3px 0; }
.preview-row span { color: #97897c; width: 64px; flex: none; }
.preview-row code { font-family: 'JetBrains Mono', monospace; color: #a34824; word-break: break-all; }
</style>
