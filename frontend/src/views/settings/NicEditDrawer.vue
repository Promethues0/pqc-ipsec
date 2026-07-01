<template>
  <a-drawer :visible="visible" :width="480" title="网卡编辑" @cancel="close" @ok="save" ok-text="确认" cancel-text="取消">
    <div class="sec">基本信息</div>
    <a-form layout="horizontal" auto-label-width>
      <a-form-item label="网卡名称"><a-input v-model="form.name" disabled /></a-form-item>
    </a-form>

    <div class="sec">网络配置</div>
    <a-tabs v-model:active-key="ipv">
      <!-- IPv4 -->
      <a-tab-pane key="v4" title="IPV4">
        <div class="sub">主地址</div>
        <a-form layout="vertical">
          <a-form-item label="IPV4地址" required><a-input v-model="form.v4.addr" placeholder="例：192.168.1.1" /></a-form-item>
          <a-form-item label="子网掩码" required><a-input v-model="form.v4.mask" placeholder="例：255.255.255.0" /></a-form-item>
          <a-form-item label="网关"><a-input v-model="form.v4.gw" placeholder="请输入IPV4网关" /></a-form-item>
        </a-form>
        <div class="sub">拓展IPV4</div>
        <a-table :data="form.v4.ext" :pagination="false" size="small" row-key="id">
          <template #columns>
            <a-table-column title="地址" data-index="addr" />
            <a-table-column title="子网掩码" data-index="mask" />
            <a-table-column title="操作" :width="110">
              <template #cell="{ record }">
                <div class="action-cell">
                  <span class="text-link" @click="record._edit = true">编辑</span>
                  <span class="text-danger" @click="form.v4.ext = form.v4.ext.filter(x=>x.id!==record.id)">删除</span>
                </div>
              </template>
            </a-table-column>
          </template>
        </a-table>
        <a-button long type="dashed" style="margin-top:10px" @click="addExt('v4')"><template #icon><icon-plus /></template>新增</a-button>
        <div class="sub">DNS配置</div>
        <a-form layout="horizontal" auto-label-width>
          <a-form-item label="首选DNS地址"><a-input v-model="form.v4.dns1" placeholder="请输入" /></a-form-item>
          <a-form-item label="备选DNS地址"><a-input v-model="form.v4.dns2" placeholder="请输入" /></a-form-item>
        </a-form>
      </a-tab-pane>

      <!-- IPv6 -->
      <a-tab-pane key="v6" title="IPV6">
        <a-checkbox v-model="form.v6.enabled" style="margin-bottom:16px">启用IPV6</a-checkbox>
        <template v-if="form.v6.enabled">
          <div class="sub">主地址</div>
          <a-form layout="vertical">
            <a-form-item label="IPV6地址" required><a-input v-model="form.v6.addr" placeholder="例：FEC0::1" /></a-form-item>
            <a-form-item label="前缀" required><a-input v-model="form.v6.prefix" placeholder="例：64" /></a-form-item>
            <a-form-item label="网关"><a-input v-model="form.v6.gw" placeholder="请输入IPV6网关" /></a-form-item>
          </a-form>
          <div class="sub">拓展IPV6</div>
          <a-table :data="form.v6.ext" :pagination="false" size="small" row-key="id">
            <template #columns>
              <a-table-column title="地址" data-index="addr" />
              <a-table-column title="前缀" data-index="prefix" :width="90" />
              <a-table-column title="操作" :width="110">
                <template #cell="{ record }">
                  <div class="action-cell"><span class="text-link">编辑</span><span class="text-danger" @click="form.v6.ext = form.v6.ext.filter(x=>x.id!==record.id)">删除</span></div>
                </template>
              </a-table-column>
            </template>
          </a-table>
          <a-button long type="dashed" style="margin-top:10px" @click="addExt('v6')"><template #icon><icon-plus /></template>新增</a-button>
          <div class="sub">DNS配置</div>
          <a-form layout="horizontal" auto-label-width>
            <a-form-item label="首选DNS地址"><a-input v-model="form.v6.dns1" placeholder="请输入" /></a-form-item>
            <a-form-item label="备选DNS地址"><a-input v-model="form.v6.dns2" placeholder="请输入" /></a-form-item>
          </a-form>
        </template>
      </a-tab-pane>
    </a-tabs>
  </a-drawer>
</template>

<script setup>
import { reactive, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'

const props = defineProps({ visible: Boolean, nic: Object })
const emit = defineEmits(['update:visible', 'saved'])
const ipv = ref('v4')

function blank() {
  return {
    name: 'eth0',
    v4: { addr: '', mask: '', gw: '', ext: [], dns1: '', dns2: '' },
    v6: { enabled: false, addr: '', prefix: '', gw: '', ext: [], dns1: '', dns2: '' },
  }
}
const form = reactive(blank())

watch(() => props.visible, (v) => {
  if (v && props.nic) {
    Object.assign(form, blank())
    form.name = props.nic.name
    form.v4.addr = props.nic.ipv4 === '—' ? '' : props.nic.ipv4
    form.v4.gw = props.nic.gw4 === '—' ? '' : props.nic.gw4
    form.v4.mask = '255.255.255.0'
    form.v4.ext = [{ id: 1, addr: '192.168.1.1', mask: '255.255.255.0' }]
    form.v6.enabled = props.nic.ipv6 !== '—'
    form.v6.addr = props.nic.ipv6 === '—' ? '' : props.nic.ipv6
    form.v6.prefix = '64'
    ipv.value = 'v4'
  }
})

let extId = 100
function addExt(v) { form[v].ext.push(v === 'v4' ? { id: ++extId, addr: '', mask: '' } : { id: ++extId, addr: '', prefix: '64' }) }
function close() { emit('update:visible', false) }
function save() { emit('saved', { ...form }); Message.success('网卡配置已保存（vpp set interface ip address）'); close() }
</script>

<style scoped>
.sec { font-size: 14px; font-weight: 600; padding-bottom: 8px; margin: 4px 0 14px; border-bottom: 1px solid #f0f0f0; }
.sub { font-size: 13px; color: #4e5969; margin: 6px 0 10px; }
</style>
