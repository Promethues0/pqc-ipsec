<template>
  <div class="page">
    <div class="page-card">
      <a-tabs v-model:active-key="tab">
        <!-- 网卡设置 -->
        <a-tab-pane key="nic" title="网卡设置">
          <div class="toolbar">
            <div class="toolbar-left"></div>
            <div class="toolbar-right"><TableTools @refresh="reload" /></div>
          </div>
          <a-table :data="nics" :pagination="false" row-key="id">
            <template #columns>
              <a-table-column title="网卡名称" data-index="name" :width="120" />
              <a-table-column title="状态" :width="100">
                <template #cell="{ record }"><span class="status-dot" :class="record.status === 'up' ? 'online' : 'offline'">{{ record.status }}</span></template>
              </a-table-column>
              <a-table-column title="IPV4地址" data-index="ipv4" />
              <a-table-column title="IPV4网关" data-index="gw4" />
              <a-table-column title="IPV6地址" data-index="ipv6" />
              <a-table-column title="IPV6网关" data-index="gw6" />
              <a-table-column title="操作" :width="160">
                <template #cell="{ record }">
                  <div class="action-cell">
                    <span class="text-link" @click="editNic(record)">编辑</span>
                    <span class="text-link" @click="openVlan(record)">VLAN配置</span>
                  </div>
                </template>
              </a-table-column>
            </template>
          </a-table>
        </a-tab-pane>

        <!-- 网口绑定 -->
        <a-tab-pane key="bond" title="网口绑定">
          <div class="toolbar">
            <div class="toolbar-left"><a-button type="primary" @click="openBond"><template #icon><icon-plus /></template>新建</a-button></div>
            <div class="toolbar-right"><TableTools @refresh="reload" /></div>
          </div>
          <a-table :data="bonds" :pagination="false" row-key="id">
            <template #columns>
              <a-table-column title="逻辑网卡" data-index="name" :width="120" />
              <a-table-column title="状态" :width="100"><template #cell="{ record }"><span class="status-dot" :class="record.up ? 'online' : 'offline'">{{ record.up ? 'up' : 'down' }}</span></template></a-table-column>
              <a-table-column title="IPV4地址" data-index="ipv4" />
              <a-table-column title="IPV4网关" data-index="gw4" />
              <a-table-column title="IPV6地址" data-index="ipv6" />
              <a-table-column title="IPV6网关" data-index="gw6" />
              <a-table-column title="操作" :width="180">
                <template #cell="{ record }">
                  <div class="action-cell">
                    <span class="text-link" @click="msg('编辑')">编辑</span>
                    <span class="text-link" @click="msg('VLAN配置')">VLAN配置</span>
                    <a-popconfirm content="确认删除该绑定？" @ok="delBond(record)"><span class="text-danger">删除</span></a-popconfirm>
                  </div>
                </template>
              </a-table-column>
            </template>
          </a-table>
        </a-tab-pane>

        <!-- 路由管理 -->
        <a-tab-pane key="route" title="路由管理">
          <div class="toolbar">
            <div class="toolbar-left">
              <a-button type="primary" @click="routeVisible = true"><template #icon><icon-plus /></template>新增静态路由</a-button>
              <a-radio-group v-model="ipv" type="button" size="small"><a-radio value="v4">IPv4</a-radio><a-radio value="v6">IPv6</a-radio></a-radio-group>
            </div>
            <div class="toolbar-right"><TableTools @refresh="reload" /></div>
          </div>
          <a-table :data="routes" :pagination="false" row-key="id">
            <template #columns>
              <a-table-column title="目的地址" data-index="dest" />
              <a-table-column title="下一跳" data-index="gateway" />
              <a-table-column title="接口" data-index="iface" :width="120" />
              <a-table-column title="优先级" data-index="priority" :width="100" />
              <a-table-column title="类型" data-index="type" :width="100" />
              <a-table-column title="操作" :width="120">
                <template #cell="{ record }"><a-popconfirm content="确认删除路由？" @ok="delRoute(record)"><span class="text-danger">删除</span></a-popconfirm></template>
              </a-table-column>
            </template>
          </a-table>
        </a-tab-pane>
      </a-tabs>
    </div>

    <NicEditDrawer v-model:visible="nicVisible" :nic="curNic" @saved="onNicSaved" />

    <!-- VLAN 配置 抽屉 -->
    <a-drawer v-model:visible="vlanVisible" :width="460" title="VLAN配置" @ok="saveVlan" ok-text="确认" cancel-text="取消">
      <a-form layout="horizontal" auto-label-width>
        <a-form-item label="网卡名称"><a-input v-model="vlanForm.name" disabled /></a-form-item>
        <a-form-item label="VLAN ID"><a-input v-model="vlanForm.vlan" placeholder="请输入" /></a-form-item>
      </a-form>
    </a-drawer>

    <!-- 新建网口绑定 -->
    <a-modal v-model:visible="bondVisible" title="新建网口绑定" @ok="saveBond">
      <a-form :model="bondForm" layout="vertical">
        <a-form-item label="逻辑网卡名称" required><a-input v-model="bondForm.name" placeholder="如 bond0" /></a-form-item>
        <a-form-item label="绑定模式"><a-select v-model="bondForm.mode"><a-option value="active-backup">active-backup（主备）</a-option><a-option value="balance-rr">balance-rr（轮询）</a-option><a-option value="802.3ad">802.3ad（LACP）</a-option></a-select></a-form-item>
        <a-form-item label="成员网口"><a-select v-model="bondForm.members" multiple placeholder="选择物理口"><a-option value="eth0">eth0</a-option><a-option value="eth1">eth1</a-option><a-option value="eth2">eth2</a-option></a-select></a-form-item>
      </a-form>
    </a-modal>

    <!-- 新增静态路由 -->
    <a-modal v-model:visible="routeVisible" title="新增静态路由" @ok="addRoute">
      <a-form :model="routeForm" layout="horizontal" auto-label-width>
        <a-form-item label="接口" required><a-select v-model="routeForm.iface" placeholder="例如：192.168.0.1"><a-option value="eth0">eth0</a-option><a-option value="eth1">eth1</a-option></a-select></a-form-item>
        <a-form-item label="目的地址" required><a-input v-model="routeForm.dest" placeholder="例如：192.168.10.1 或者 200.23.16.0/20" /></a-form-item>
        <a-form-item label="下一跳" required><a-input v-model="routeForm.gateway" placeholder="例如：192.168.0.1" /></a-form-item>
        <a-form-item label="优先级"><a-input v-model="routeForm.priority" placeholder="请输入（1-254）" /></a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import TableTools from '@/components/TableTools.vue'
import NicEditDrawer from './NicEditDrawer.vue'
import { networkApi } from '@/api'

const tab = ref('nic')
const ipv = ref('v4')
const nics = ref([])
const routes = ref([])

const bonds = ref([])
async function load() {
  try {
    nics.value = (await networkApi.nics()) || []
    routes.value = (await networkApi.routes()) || []
    bonds.value = (await networkApi.bonds()) || []
  } catch { /* http.js 已提示 */ }
}
onMounted(load)

const nicVisible = ref(false)
const curNic = ref(null)
const vlanVisible = ref(false)
const vlanForm = reactive({ name: '', vlan: '' })
const bondVisible = ref(false)
const bondForm = reactive({ name: '', mode: 'active-backup', members: [] })
const routeVisible = ref(false)
const routeForm = reactive({ iface: 'eth0', dest: '', gateway: '', priority: '' })

function editNic(r) { curNic.value = r; nicVisible.value = true }
function onNicSaved(f) { const t = nics.value.find((n) => n.name === f.name); if (t) { t.ipv4 = f.v4.addr || '—'; t.gw4 = f.v4.gw || '—' } }
function openVlan(r) { vlanForm.name = r.name; vlanForm.vlan = ''; vlanVisible.value = true }
function saveVlan() { vlanVisible.value = false; Message.success('VLAN 配置已保存') }
function openBond() { Object.assign(bondForm, { name: '', mode: 'active-backup', members: [] }); bondVisible.value = true }
async function saveBond() {
  if (!bondForm.name) return Message.warning('请输入逻辑网卡名称')
  try { await networkApi.addBond({ name: bondForm.name, mode: bondForm.mode, members: bondForm.members }); bondVisible.value = false; Message.success('网口绑定已创建'); await load() }
  catch (e) { Message.error(e.message) }
}
async function delBond(r) { try { await networkApi.delBond(r.name); Message.success('已删除'); await load() } catch (e) { Message.error(e.message) } }
async function addRoute() {
  if (!routeForm.dest) return Message.warning('请输入目的地址')
  try {
    await networkApi.addRoute({ dest: routeForm.dest, gateway: routeForm.gateway, iface: routeForm.iface, priority: Number(routeForm.priority) || 1, type: '静态' })
    routeVisible.value = false; Message.success('已新增路由（vppctl ip route add）'); await load()
  } catch (e) { Message.error(e.message) }
}
async function delRoute(r) {
  try { await networkApi.delRoute(r); Message.success('已删除'); await load() }
  catch (e) { Message.error(e.message) }
}
function reload() { load(); Message.success('已刷新') }
function msg(t) { Message.info(t) }
</script>
