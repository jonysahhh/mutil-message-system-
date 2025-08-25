<template>
  <PageContainer title="路由配置" subtitle="可视化的路由规则配置和管理">
    <div class="routing-layout">
      <!-- 左侧规则列表 -->
      <div class="rules-panel">
        <el-card shadow="never">
          <template #header>
            <div class="panel-header">
              <span>路由规则</span>
              <el-button type="primary" size="small" @click="handleAddRule">
                <el-icon><Plus /></el-icon>
                新增规则
              </el-button>
            </div>
          </template>

          <div class="rules-toolbar">
            <el-input
              v-model="searchKeyword"
              placeholder="搜索规则名称"
              clearable
              size="small"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-select
              v-model="statusFilter"
              placeholder="状态筛选"
              size="small"
              clearable
            >
              <el-option label="全部" value="" />
              <el-option label="启用" value="enabled" />
              <el-option label="禁用" value="disabled" />
            </el-select>
            <el-button
              size="small"
              :loading="loading"
              @click="loadRules"
              title="刷新列表"
            >
              <el-icon><Refresh /></el-icon>
            </el-button>
          </div>

          <!-- 筛选状态提示 -->
          <div v-if="searchKeyword || statusFilter" class="filter-status">
            <el-tag size="small" closable @close="clearFilters">
              <template v-if="searchKeyword">
                搜索: {{ searchKeyword }}
              </template>
              <template v-if="searchKeyword && statusFilter"> | </template>
              <template v-if="statusFilter">
                状态: {{ statusFilter === 'enabled' ? '启用' : '禁用' }}
              </template>
            </el-tag>
            <span class="result-count">共 {{ routingRules.length }} 条结果</span>
          </div>

          <div class="rules-list" v-loading="loading">
            <div v-if="!loading && routingRules.length === 0" class="empty-state">
              <el-empty description="暂无路由规则" />
            </div>
            <draggable
              v-else
              v-model="routingRules"
              item-key="id"
              handle=".drag-handle"
              @end="handleDragEnd"
            >
              <template #item="{ element: rule, index }">
                <div
                  class="rule-item"
                  :class="{
                    active: selectedRule && selectedRule.id === rule.id,
                    disabled: rule.status === 'disabled',
                  }"
                  @click="selectRule(rule)"
                >
                  <div class="rule-header">
                    <el-icon class="drag-handle">
                      <Rank />
                    </el-icon>
                    <div class="rule-info">
                      <div class="rule-name">{{ rule.name }}</div>
                      <div class="rule-desc">{{ rule.description }}</div>
                    </div>
                    <div class="rule-actions">
                      <el-switch
                        v-model="rule.enabled"
                        size="small"
                        @change="handleToggleRule(rule)"
                      />
                      <el-dropdown trigger="click" @command="handleRuleAction">
                        <el-button type="text" size="small">
                          <el-icon><MoreFilled /></el-icon>
                        </el-button>
                        <template #dropdown>
                          <el-dropdown-menu>
                            <el-dropdown-item
                              :command="{ action: 'edit', rule }"
                            >
                              编辑
                            </el-dropdown-item>
                            <el-dropdown-item
                              :command="{ action: 'copy', rule }"
                            >
                              复制
                            </el-dropdown-item>
                            <el-dropdown-item
                              :command="{ action: 'test', rule }"
                            >
                              测试
                            </el-dropdown-item>
                            <el-dropdown-item
                              :command="{ action: 'delete', rule }"
                              divided
                            >
                              删除
                            </el-dropdown-item>
                          </el-dropdown-menu>
                        </template>
                      </el-dropdown>
                    </div>
                  </div>

                  <div class="rule-meta">
                    <el-tag
                      size="small"
                      :type="
                        rule.priority === 'high'
                          ? 'danger'
                          : rule.priority === 'medium'
                            ? 'warning'
                            : 'info'
                      "
                    >
                      {{ getPriorityText(rule.priority) }}
                    </el-tag>
                    <span class="rule-order">顺序: {{ index + 1 }}</span>
                    <span class="rule-matches"
                      >匹配: {{ rule.matchCount || 0 }}</span
                    >
                  </div>
                </div>
              </template>
            </draggable>
          </div>
        </el-card>
      </div>

      <!-- 右侧配置面板 -->
      <div class="config-panel">
        <el-card v-if="selectedRule" shadow="never">
          <template #header>
            <div class="panel-header">
              <span>规则配置</span>
              <div class="header-actions">
                <el-button size="small" @click="handleTestRule">
                  <el-icon><Promotion /></el-icon>
                  测试规则
                </el-button>
                <el-button type="primary" size="small" @click="handleSaveRule">
                  <el-icon><Check /></el-icon>
                  保存
                </el-button>
              </div>
            </div>
          </template>

          <el-form
            ref="ruleFormRef"
            :model="selectedRule"
            :rules="ruleFormRules"
            label-width="100px"
          >
            <!-- 基本信息 -->
            <div class="form-section">
              <h4 class="section-title">基本信息</h4>

              <el-form-item label="规则名称" prop="name">
                <el-input
                  v-model="selectedRule.name"
                  placeholder="请输入规则名称"
                />
              </el-form-item>

              <el-form-item label="规则描述" prop="description">
                <el-input
                  v-model="selectedRule.description"
                  type="textarea"
                  :rows="2"
                  placeholder="请输入规则描述"
                />
              </el-form-item>

              <el-form-item label="优先级" prop="priority">
                <el-select
                  v-model="selectedRule.priority"
                  placeholder="请选择优先级"
                >
                  <el-option label="高" value="high" />
                  <el-option label="中" value="medium" />
                  <el-option label="低" value="low" />
                </el-select>
              </el-form-item>

              <el-form-item label="状态">
                <el-switch
                  v-model="selectedRule.enabled"
                  active-text="启用"
                  inactive-text="禁用"
                />
              </el-form-item>
            </div>

            <!-- 匹配条件 -->
            <div class="form-section">
              <h4 class="section-title">匹配条件</h4>

              <div class="conditions-list">
                <div
                  v-for="(condition, index) in selectedRule.conditions"
                  :key="index"
                  class="condition-item"
                >
                  <el-select
                    v-model="condition.field"
                    placeholder="选择字段"
                    style="width: 120px"
                  >
                    <el-option label="来源服务" value="source" />
                    <el-option label="消息类型" value="messageType" />
                    <el-option label="接收者" value="recipient" />
                    <el-option label="标签" value="tags" />
                    <el-option label="优先级" value="priority" />
                  </el-select>

                  <el-select
                    v-model="condition.operator"
                    placeholder="操作符"
                    style="width: 100px"
                  >
                    <el-option label="等于" value="equals" />
                    <el-option label="包含" value="contains" />
                    <el-option label="匹配" value="matches" />
                    <el-option label="不等于" value="not_equals" />
                  </el-select>

                  <el-input
                    v-model="condition.value"
                    placeholder="匹配值"
                    style="flex: 1"
                  />

                  <el-button
                    type="text"
                    @click="removeCondition(index)"
                    class="danger-text"
                  >
                    <el-icon><Delete /></el-icon>
                  </el-button>
                </div>

                <el-button type="text" @click="addCondition">
                  <el-icon><Plus /></el-icon>
                  添加条件
                </el-button>
              </div>

              <el-form-item label="条件关系">
                <el-radio-group v-model="selectedRule.conditionLogic">
                  <el-radio label="AND">所有条件都满足</el-radio>
                  <el-radio label="OR">任一条件满足</el-radio>
                </el-radio-group>
              </el-form-item>
            </div>

            <!-- 路由动作 -->
            <div class="form-section">
              <h4 class="section-title">路由动作</h4>

              <el-form-item label="目标渠道" prop="targetChannels">
                <el-checkbox-group v-model="selectedRule.targetChannels">
                  <el-checkbox label="email">邮件</el-checkbox>
                  <el-checkbox label="sms">短信</el-checkbox>
                  <el-checkbox label="push">推送</el-checkbox>
                  <el-checkbox label="webhook">Webhook</el-checkbox>
                </el-checkbox-group>
              </el-form-item>

              <el-form-item label="模板ID">
                <el-input
                  v-model="selectedRule.templateId"
                  placeholder="请输入模板ID（可选）"
                />
              </el-form-item>

              <el-form-item label="延迟发送">
                <el-input-number
                  v-model="selectedRule.delaySeconds"
                  :min="0"
                  :max="86400"
                  placeholder="延迟秒数"
                />
                <span class="form-help">设置为0表示立即发送</span>
              </el-form-item>

              <el-form-item label="重试次数">
                <el-input-number
                  v-model="selectedRule.maxRetries"
                  :min="0"
                  :max="10"
                />
              </el-form-item>
            </div>
          </el-form>
        </el-card>

        <!-- 空状态 -->
        <div v-else class="empty-state">
          <el-empty description="请选择一个路由规则进行配置" />
        </div>
      </div>
    </div>

    <!-- 规则测试对话框 -->
    <el-dialog v-model="testDialogVisible" title="规则测试" width="600px">
      <div class="test-form">
        <el-form :model="testData" label-width="100px">
          <el-form-item label="来源服务">
            <el-input v-model="testData.source" placeholder="请输入来源服务" />
          </el-form-item>

          <el-form-item label="消息类型">
            <el-input
              v-model="testData.messageType"
              placeholder="请输入消息类型"
            />
          </el-form-item>

          <el-form-item label="接收者">
            <el-input v-model="testData.recipient" placeholder="请输入接收者" />
          </el-form-item>

          <el-form-item label="标签">
            <el-input
              v-model="testData.tags"
              placeholder="请输入标签（逗号分隔）"
            />
          </el-form-item>

          <el-form-item label="优先级">
            <el-select v-model="testData.priority" placeholder="请选择优先级">
              <el-option label="高" value="high" />
              <el-option label="中" value="medium" />
              <el-option label="低" value="low" />
            </el-select>
          </el-form-item>
        </el-form>

        <div v-if="testResult" class="test-result">
          <h4>测试结果</h4>
          <div class="result-item">
            <span class="result-label">匹配状态:</span>
            <el-tag :type="testResult.matched ? 'success' : 'danger'">
              {{ testResult.matched ? "匹配" : "不匹配" }}
            </el-tag>
          </div>
          <div v-if="testResult.matched" class="result-item">
            <span class="result-label">目标渠道:</span>
            <el-tag
              v-for="channel in testResult.targetChannels"
              :key="channel"
              size="small"
              style="margin-right: 8px"
            >
              {{ getChannelName(channel) }}
            </el-tag>
          </div>
          <div v-if="testResult.reason" class="result-item">
            <span class="result-label">原因:</span>
            <span>{{ testResult.reason }}</span>
          </div>
        </div>
      </div>

      <template #footer>
        <el-button @click="testDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="runTest">执行测试</el-button>
      </template>
    </el-dialog>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  Plus,
  Search,
  Rank,
  MoreFilled,
  Promotion,
  Check,
  Delete,
  Refresh,
} from "@element-plus/icons-vue";
import draggable from "vuedraggable";
import PageContainer from "@/components/PageContainer.vue";
import { useRoutingStore } from "@/stores/routing";

const routingStore = useRoutingStore();

// 响应式数据
const loading = ref(false);
const searchKeyword = ref("");
const statusFilter = ref("");
const selectedRule = ref(null);
const testDialogVisible = ref(false);
const ruleFormRef = ref();

// 路由规则列表
const routingRules = ref([]);

// 测试数据
const testData = reactive({
  source: "",
  messageType: "",
  recipient: "",
  tags: "",
  priority: "",
});

const testResult = ref(null);

// 表单验证规则
const ruleFormRules = {
  name: [{ required: true, message: "请输入规则名称", trigger: "blur" }],
  description: [{ required: true, message: "请输入规则描述", trigger: "blur" }],
  priority: [{ required: true, message: "请选择优先级", trigger: "change" }],
  targetChannels: [
    { required: true, message: "请选择至少一个目标渠道", trigger: "change" },
  ],
};

// 计算属性
const filteredRules = computed(() => {
  let rules = routingRules.value;

  if (searchKeyword.value) {
    rules = rules.filter((rule) =>
      rule.name.toLowerCase().includes(searchKeyword.value.toLowerCase())
    );
  }

  if (statusFilter.value) {
    rules = rules.filter((rule) =>
      statusFilter.value === "enabled" ? rule.enabled : !rule.enabled
    );
  }

});

// 方法
const getPriorityText = (priority) => {
  const textMap = {
    high: "高",
    medium: "中",
    low: "低",
  };
  return textMap[priority] || priority;
};

const getChannelName = (channel) => {
  const nameMap = {
    email: "邮件",
    sms: "短信",
    push: "推送",
    webhook: "Webhook",
  };
  return nameMap[channel] || channel;
};

const selectRule = (rule) => {
  selectedRule.value = { ...rule };
};

const handleAddRule = () => {
  const newRule = {
    id: 0,
    name: "新规则",
    description: "",
    priority: "medium",
    enabled: true,
    conditions: [],
    conditionLogic: "AND",
    targetChannels: [],
    templateId: "",
    delaySeconds: 0,
    maxRetries: 3,
    matchCount: 0,
  };

  routingRules.value.unshift(newRule);
  selectRule(newRule);
};

const handleToggleRule = async (rule) => {
  try {
    await routingStore.updateRule(rule.id, { enabled: rule.enabled });
    ElMessage.success(`规则已${rule.enabled ? "启用" : "禁用"}`);
  } catch (error) {
    ElMessage.error("操作失败");
    rule.enabled = !rule.enabled; // 回滚状态
  }
};

const handleRuleAction = async ({ action, rule }) => {
  switch (action) {
    case "edit":
      selectRule(rule);
      break;
    case "copy":
      const copiedRule = {
        ...rule,
        id: 0,
        name: `${rule.name}  - 副本`,
      };
      selectRule(copiedRule);
      routingRules.value.splice(
        routingRules.value.findIndex((r) => r.id === rule.id) + 1,
        0,
        copiedRule
      );
      ElMessage.success("规则已复制");
      break;
    case "test":
      selectedRule.value = rule;
      testDialogVisible.value = true;
      break;
    case "delete":
      try {
        await ElMessageBox.confirm("确定要删除这个规则吗？", "删除确认", {
          type: "warning",
        });
        await routingStore.deleteRule(rule.id);
        routingRules.value = routingRules.value.filter((r) => r.id !== rule.id);
        if (selectedRule.value?.id === rule.id) {
          selectedRule.value = null;
        }
        ElMessage.success("规则已删除");
      } catch (error) {
        if (error !== "cancel") {
          ElMessage.error("删除失败");
        }
      }
      break;
  }
};

const handleDragEnd = async () => {
  try {
    const ruleIds = routingRules.value.map((rule) => rule.id);
    await routingStore.updateRuleOrder(ruleIds);
    ElMessage.success("规则顺序已更新");
  } catch (error) {
    ElMessage.error("更新顺序失败");
  }
};

const addCondition = () => {
  if (!selectedRule.value.conditions) {
    selectedRule.value.conditions = [];
  }
  selectedRule.value.conditions.push({
    field: "",
    operator: "equals",
    value: "",
  });
};

const removeCondition = (index) => {
  selectedRule.value.conditions.splice(index, 1);
};

const handleSaveRule = async () => {
  try {
    await ruleFormRef.value.validate();

    // 转换为后端格式
    const backendRule = transformFrontendRule(selectedRule.value);

    if (selectedRule.value.id && selectedRule.value.id !== Date.now()) {
      // 更新现有规则
      await routingStore.updateRule(selectedRule.value.id, backendRule);
    } else {
      // 创建新规则
      await routingStore.createRule(backendRule);
    }

    // 重新加载数据
    await loadRules();

    ElMessage.success("规则保存成功");
  } catch (error) {
    if (error !== false) {
      // 不是表单验证错误
      ElMessage.error("保存失败");
      console.error("保存失败:", error);
    }
  }
};

const handleTestRule = () => {
  testDialogVisible.value = true;
  testResult.value = null;
};

const runTest = async () => {
  try {
    const result = await routingStore.testRule(selectedRule.value, testData);
    testResult.value = result;
  } catch (error) {
    ElMessage.error("测试失败");
  }
};

const loadRules = async () => {
  loading.value = true;
  try {
    const params = {
      page: 1,
      size: 100, // 增加每页数量以获取更多数据
      name: searchKeyword.value || undefined, // 空字符串转为undefined
      enabled: statusFilter.value === 'enabled' ? true : statusFilter.value === 'disabled' ? false : undefined,
    };

    // 清理undefined参数
    Object.keys(params).forEach(key => {
      if (params[key] === undefined) {
        delete params[key];
      }
    });

    console.log('加载规则参数:', params);
    const data = await routingStore.getRules(params);
    console.log('后端返回数据:', data);

    // 转换后端数据格式
    const rules = Array.isArray(data) ? data : (data.list || []);
    routingRules.value = rules.map((rule) => transformBackendRule(rule));

    console.log('转换后的规则数据:', routingRules.value);
  } catch (error) {
    ElMessage.error("加载规则失败");
    console.error("加载规则失败:", error);
  } finally {
    loading.value = false;
  }
};
 
// 数据转换函数
const transformBackendRule = (backendRule) => {
  return {
    id: backendRule.id,
    name: backendRule.name,
    description: backendRule.description,
    priority: backendRule.priority,
    enabled: backendRule.enabled,
    conditions: transformConditions(backendRule.conditions),
    conditionLogic: "AND", // 默认值，可以根据后端数据调整
    targetChannels: transformActions(backendRule.actions),
    templateId: backendRule.actions?.template_id || "",
    delaySeconds: backendRule.actions?.delay_seconds || 0,
    maxRetries: backendRule.actions?.max_retries || 3,
    matchCount: 0, // 如果后端有统计数据可以使用
    createTime: backendRule.created_at,
    updateTime: backendRule.updated_at,
  };
};


const transformConditions = (backendConditions) => {
  if (!backendConditions || typeof backendConditions !== "object") {
    return [];
  }

  const conditions = [];
  for (const [field, condition] of Object.entries(backendConditions)) {
    if (typeof condition === "object" && condition !== null) {
      for (const [operator, value] of Object.entries(condition)) {
        conditions.push({
          field: transformFieldName(field),
          operator: transformOperator(operator),
          value: value,
        });
      }
    }
  }
  return conditions;
};

const transformFieldName = (field) => {
  const fieldMap = {
    channel_type: "messageType",
    content_type: "messageType",
    source: "source",
    priority: "priority",
    recipient: "recipient",
  };
  return fieldMap[field] || field;
};

const transformOperator = (operator) => {
  const operatorMap = {
    eq: "equals",
    ne: "not_equals",
    contains: "contains",
    in: "contains",
    starts_with: "matches",
    ends_with: "matches",
  };
  return operatorMap[operator] || operator;
};

const transformActions = (backendActions) => {
  if (!backendActions || typeof backendActions !== "object") {
    return [];
  }

  // 从actions中提取渠道信息
  if (backendActions.channels && Array.isArray(backendActions.channels)) {
    return backendActions.channels.map((channelId) => {
      // 这里需要根据实际的渠道ID映射到渠道类型
      // 可能需要调用渠道API获取映射关系
      return transformChannelId(channelId);
    });
  }

  return [];
};

const transformChannelId = (channelId) => {
  // 这里需要根据实际情况映射渠道ID到渠道类型
  // 暂时返回默认值，实际使用时需要维护一个映射表
  const channelMap = {
    1: "email",
    2: "sms",
    3: "push",
    4: "webhook",
  };
  return channelMap[channelId] || "email";
};

// 反向转换：将前端格式转换为后端格式
const transformFrontendRule = (frontendRule) => {
  return {
    id: frontendRule.id,
    name: frontendRule.name,
    description: frontendRule.description,
    priority: frontendRule.priority,
    enabled: frontendRule.enabled,
    conditions: transformConditionsToBackend(frontendRule.conditions),
    actions: transformActionsToBackend(frontendRule),
  };
};

const transformPriorityToNumber = (priority) => {
  const priorityMap = {
    high: 10,
    medium: 5,
    low: 1,
  };
  return priorityMap[priority] || 5;
};

const transformConditionsToBackend = (conditions) => {
  if (!Array.isArray(conditions)) {
    return {};
  }

  const backendConditions = {};
  conditions.forEach((condition) => {
    const field = transformFieldNameToBackend(condition.field);
    const operator = transformOperatorToBackend(condition.operator);

    if (!backendConditions[field]) {
      backendConditions[field] = {};
    }
    backendConditions[field][operator] = condition.value;
  });

  return backendConditions;
};

const transformFieldNameToBackend = (field) => {
  const fieldMap = {
    messageType: "channel_type",
    source: "source",
    priority: "priority",
    recipient: "recipient",
    tags: "tags",
  };
  return fieldMap[field] || field;
};

const transformOperatorToBackend = (operator) => {
  const operatorMap = {
    equals: "eq",
    not_equals: "ne",
    contains: "contains",
    matches: "contains",
  };
  return operatorMap[operator] || operator;
};

const transformActionsToBackend = (frontendRule) => {
  return {
    channels: transformChannelsToIds(frontendRule.targetChannels),
    strategy: "multiple",
    template_id: frontendRule.templateId,
    delay_seconds: frontendRule.delaySeconds,
    max_retries: frontendRule.maxRetries,
  };
};

const transformChannelsToIds = (channels) => {
  if (!Array.isArray(channels)) {
    return [];
  }

  const channelMap = {
    email: 1,
    sms: 2,
    push: 3,
    webhook: 4,
  };

  return channels.map((channel) => channelMap[channel]).filter((id) => id);
};

// 防抖定时器
let debounceTimer = null;

// 防抖加载规则
const debouncedLoadRules = () => {
  if (debounceTimer) {
    clearTimeout(debounceTimer);
  }
  debounceTimer = setTimeout(() => {
    loadRules();
  }, 300); // 300ms防抖
};

// 清除筛选条件
const clearFilters = () => {
  searchKeyword.value = '';
  statusFilter.value = '';
};

// 监听筛选条件变化
watch([searchKeyword, statusFilter], () => {
  console.log('筛选条件变化:', {
    searchKeyword: searchKeyword.value,
    statusFilter: statusFilter.value
  });
  debouncedLoadRules();
}, {
  // 深度监听
  deep: true
});

// 初始化
onMounted(() => {
  loadRules();
});
</script>

<style lang="scss" scoped>
.routing-layout {
  display: grid;
  grid-template-columns: 400px 1fr;
  gap: 20px;
  height: calc(100vh - 140px);
}

.rules-panel {
  .panel-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}

.rules-toolbar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.filter-status {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
  padding: 8px 12px;
  background: var(--el-fill-color-lighter);
  border-radius: 6px;
  font-size: 12px;

  .result-count {
    color: var(--el-text-color-secondary);
  }
}

.rules-list {
  max-height: calc(100vh - 280px);
  overflow-y: auto;

  .empty-state {
    display: flex;
    justify-content: center;
    align-items: center;
    height: 200px;
  }
}

.rule-item {
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.3s ease;

  &:hover {
    border-color: var(--el-color-primary);
    box-shadow: 0 2px 8px rgba(24, 144, 255, 0.1);
  }

  &.active {
    border-color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
  }

  &.disabled {
    opacity: 0.6;
    background: var(--el-fill-color-lighter);
  }
}

.rule-header {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 12px;

  .drag-handle {
    cursor: move;
    color: var(--el-text-color-disabled);
    margin-top: 2px;
  }

  .rule-info {
    flex: 1;

    .rule-name {
      font-weight: 600;
      color: var(--el-text-color-primary);
      margin-bottom: 4px;
    }

    .rule-desc {
      font-size: 12px;
      color: var(--el-text-color-secondary);
      line-height: 1.4;
    }
  }

  .rule-actions {
    display: flex;
    align-items: center;
    gap: 8px;
  }
}

.rule-meta {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.config-panel {
  .panel-header {
    display: flex;
    justify-content: space-between;
    align-items: center;

    .header-actions {
      display: flex;
      gap: 8px;
    }
  }
}

.form-section {
  margin-bottom: 32px;

  .section-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    margin-bottom: 16px;
    padding-bottom: 8px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }
}

.conditions-list {
  .condition-item {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 12px;
    padding: 12px;
    background: var(--el-fill-color-lighter);
    border-radius: 6px;
  }
}

.form-help {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-left: 8px;
}

.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 400px;
}

.test-form {
  .test-result {
    margin-top: 24px;
    padding: 16px;
    background: var(--el-fill-color-lighter);
    border-radius: 6px;

    h4 {
      margin-bottom: 12px;
      color: var(--el-text-color-primary);
    }

    .result-item {
      display: flex;
      align-items: center;
      margin-bottom: 8px;

      .result-label {
        font-weight: 500;
        margin-right: 8px;
        min-width: 80px;
      }
    }
  }
}

.danger-text {
  color: var(--el-color-danger);

  &:hover {
    color: var(--el-color-danger);
  }
}

// 响应式设计
@media (max-width: 1200px) {
  .routing-layout {
    grid-template-columns: 1fr;
    height: auto;
  }

  .rules-panel {
    order: 2;
  }

  .config-panel {
    order: 1;
  }
}

@media (max-width: 768px) {
  .rules-toolbar {
    flex-direction: column;
  }

  .rule-header {
    .rule-actions {
      flex-direction: column;
      gap: 4px;
    }
  }

  .condition-item {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
