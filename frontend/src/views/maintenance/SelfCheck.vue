<template>
  <div class="page">
    <div class="page-card">
      <a-tabs v-model:active-key="tab">
        <!-- 自检策略（本地配置，无独立后端） -->
        <a-tab-pane key="policy" title="自检策略">
          <div class="strategy-cards">
            <div class="sc-card">
              <div class="sc-head">
                <div class="sc-name"><div class="sc-ic boot"><icon-poweroff /></div>开机自检</div>
                <div class="sc-right"><span class="text-link" @click="showDetail">自检详情</span><a-tag color="green">成功</a-tag></div>
              </div>
              <div class="sc-row"><span>启用开关</span><a-switch v-model="boot.enabled" checked-text="开启" unchecked-text="关闭" /></div>
              <div class="sc-row"><span>最近自检</span><b>{{ boot.last }}</b></div>
              <div class="sc-foot"><a-button type="primary" @click="save('开机自检')">保存</a-button></div>
            </div>
            <div class="sc-card">
              <div class="sc-head">
                <div class="sc-name"><div class="sc-ic period"><icon-clock-circle /></div>周期自检</div>
                <div class="sc-right"><span class="text-link" @click="showDetail">自检详情</span><a-tag color="green">成功</a-tag></div>
              </div>
              <div class="sc-row"><span>启用开关</span><a-switch v-model="period.enabled" checked-text="开启" unchecked-text="关闭" /></div>
              <div class="sc-row"><span>最近自检</span><b>{{ period.last }}</b></div>
              <div class="sc-row"><span>自检周期</span><a-input-number v-model="period.hours" :min="1" :max="9999" :style="{ width: '120px' }" /><i class="unit">小时</i></div>
              <div class="sc-foot"><a-button type="primary" @click="save('周期自检')">保存</a-button></div>
            </div>
            <div class="sc-card">
              <div class="sc-head">
                <div class="sc-name"><div class="sc-ic manual"><icon-thunderbolt /></div>手动自检</div>
                <div class="sc-right"><a-tag color="green">成功</a-tag></div>
              </div>
              <div class="sc-row"><span>最近自检</span><b>{{ manual.last }}</b></div>
              <div class="sc-foot"><a-button type="primary" :loading="running" @click="runManual">开始自检</a-button></div>
            </div>
          </div>
        </a-tab-pane>

        <!-- 自检记录（后端 /maint/selfcheck） -->
        <a-tab-pane key="record" title="自检记录">
          <div class="rec-stats">
            自检次数：<b>{{ total }}</b> &nbsp;&nbsp;
            成功：<b class="ok">{{ okCount }}</b> &nbsp;&nbsp;
            失败：<b class="fail">{{ rows.length - okCount }}</b>
            <span class="rec-tools"><TableTools @refresh="load" /></span>
          </div>
          <a-table :data="rows" :pagination="false" row-key="id" :loading="loading">
            <template #columns>
              <a-table-column title="时间" data-index="time" />
              <a-table-column title="自检类型" data-index="type" :width="200" />
              <a-table-column title="结果" :width="160">
                <template #cell="{ record }">
                  <span class="res" :class="record.result === '成功' ? 'ok' : 'fail'">
                    <icon-check-circle-fill v-if="record.result === '成功'" />
                    <icon-close-circle-fill v-else />
                    {{ record.result }}
                  </span>
                </template>
              </a-table-column>
              <a-table-column title="操作" :width="140">
                <template #cell="{ record }">
                  <div class="action-cell">
                    <span class="text-link" @click="openDetail(record)">详情</span>
                    <span class="text-link" @click="msg('已导出')">导出</span>
                  </div>
                </template>
              </a-table-column>
            </template>
          </a-table>
          <div class="pager"><a-pagination :total="total" v-model:current="page" v-model:page-size="pageSize" show-total show-jumper @change="load" @page-size-change="load" /></div>
        </a-tab-pane>
      </a-tabs>
    </div>

    <a-modal v-model:visible="detailVisible" title="自检详情" :footer="false" :width="560">
      <div class="detail-head">
        <span>自检结果：<span class="res" :class="detail.result === '成功' ? 'ok' : 'fail'"><icon-check-circle-fill v-if="detail.result === '成功'" /><icon-close-circle-fill v-else />{{ detail.result }}</span></span>
        <span>自检时间：<b style="color:#165dff">{{ detail.time }}</b></span>
      </div>
      <a-table :data="detail.items" :pagination="false" row-key="name" :bordered="{ cell: true }">
        <template #columns>
          <a-table-column title="自检项目" data-index="name" />
          <a-table-column title="结果" :width="160">
            <template #cell="{ record }">
              <span class="res" :class="record.ok ? 'ok' : 'fail'"><icon-check-circle-fill v-if="record.ok" /><icon-close-circle-fill v-else />{{ record.ok ? '成功' : '失败' }}</span>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import TableTools from '@/components/TableTools.vue'
import { maintApi } from '@/api'

const tab = ref('policy')
const boot = reactive({ enabled: true, last: '2024-09-10 00:00:00' })
const period = reactive({ enabled: false, last: '2024-09-10 00:00:00', hours: 9999 })
const manual = reactive({ last: '2024-09-10 00:00:00' })
const running = ref(false)

const CHECK_ITEMS = ['密码卡自检', '随机数自检', '软固件完整性自检', '密钥完整性自检', 'SM1算法自检', 'SM2算法自检', 'SM3算法自检', 'SM4算法自检']
const rows = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const loading = ref(false)
const okCount = computed(() => rows.value.filter((r) => r.result === '成功').length)

async function load() {
  loading.value = true
  try {
    const d = await maintApi.selfCheckRecords({ page: page.value, pageSize: pageSize.value })
    rows.value = d.list || []
    total.value = d.total || 0
  } finally {
    loading.value = false
  }
}
onMounted(load)

const detailVisible = ref(false)
const detail = reactive({ result: '成功', time: '2024/12/24 00:00', items: [] })
function buildItems(allOk) { return CHECK_ITEMS.map((n, i) => ({ name: n, ok: allOk ? true : i !== 4 })) }
function openDetail(r) { detail.result = r.result; detail.time = '2024/12/24 00:00'; detail.items = buildItems(r.result === '成功'); detailVisible.value = true }
function showDetail() { detail.result = '成功'; detail.time = '2024/12/24 00:00'; detail.items = buildItems(true); detailVisible.value = true }

async function runManual() {
  running.value = true
  try { await maintApi.runSelfCheck(); manual.last = '2024/12/24 00:00:00'; Message.success('自检完成'); page.value = 1; await load() }
  catch (e) { Message.error(e.message) } finally { running.value = false }
}
function save(t) { Message.success(t + '策略已保存') }
function msg(t) { Message.success(t) }
</script>

<style scoped>
.strategy-cards { display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; }
.sc-card { background: #fff; border: 1px solid #f0f0f0; border-radius: 8px; padding: 18px; box-shadow: 0 1px 4px rgba(0,0,0,0.04); }
.sc-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 18px; }
.sc-name { display: flex; align-items: center; gap: 10px; font-weight: 600; }
.sc-ic { width: 32px; height: 32px; border-radius: 8px; display: flex; align-items: center; justify-content: center; color: #fff; font-size: 17px; }
.sc-ic.boot { background: linear-gradient(135deg,#3491fa,#165dff); }
.sc-ic.period { background: linear-gradient(135deg,#14c9c9,#0fb6b6); }
.sc-ic.manual { background: linear-gradient(135deg,#7b5cff,#5a3fe0); }
.sc-right { display: flex; align-items: center; gap: 12px; }
.sc-row { display: flex; align-items: center; gap: 12px; margin-bottom: 14px; color: #4e5969; }
.sc-row > span:first-child { width: 72px; }
.sc-row .unit { color: #86909c; font-style: normal; }
.sc-foot { display: flex; justify-content: flex-end; margin-top: 8px; }
.rec-stats { display: flex; align-items: center; gap: 6px; margin-bottom: 16px; color: #4e5969; }
.rec-stats .ok { color: #00b42a; }
.rec-stats .fail { color: #f53f3f; }
.rec-tools { margin-left: auto; }
.res { display: inline-flex; align-items: center; gap: 5px; }
.res.ok { color: #00b42a; }
.res.fail { color: #f53f3f; }
.detail-head { display: flex; justify-content: space-between; margin-bottom: 16px; color: #4e5969; }
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
@media (max-width: 1000px) { .strategy-cards { grid-template-columns: 1fr; } }
</style>
