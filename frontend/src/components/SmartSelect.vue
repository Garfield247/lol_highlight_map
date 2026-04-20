<template>
  <div class="smart-select">
    <div v-if="searchable && showSearch" class="smart-select-search">
      <input
        v-model="keyword"
        :placeholder="searchPlaceholder"
        class="smart-select-input"
      />
    </div>
    <select
      class="smart-select-native"
      :value="modelValue"
      @focus="onFocus"
      @click="onFocus"
      @change="onChange"
    >
      <option v-if="placeholder" :value="emptyValue" disabled>
        {{ placeholder }}
      </option>
      <option
        v-for="opt in filteredOptions"
        :key="opt[valueKey]"
        :value="opt[valueKey]"
      >
        {{ formatLabel(opt) }}
      </option>
      <option
        v-if="allowCreate"
        :value="createSentinel"
      >
        + {{ createLabel }}
      </option>
    </select>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";

interface OptionLike {
  [key: string]: unknown;
}

const props = withDefaults(
  defineProps<{
    modelValue: string | number;
    options: OptionLike[];
    labelKey?: string;
    valueKey?: string;
    placeholder?: string;
    searchable?: boolean;
    searchPlaceholder?: string;
    allowCreate?: boolean;
    createLabel?: string;
    // 自定义 label 渲染（可选）
    formatter?: (opt: OptionLike) => string;
    // 空值（用于占位选项）
    emptyValue?: string | number;
  }>(),
  {
    labelKey: "label",
    valueKey: "value",
    placeholder: "",
    searchable: true,
    searchPlaceholder: "输入关键字筛选",
    allowCreate: false,
    createLabel: "新建",
    emptyValue: 0
  }
);

const emit = defineEmits<{
  (e: "update:modelValue", value: string | number): void;
  (e: "create"): void;
}>();

const keyword = ref("");
const createSentinel = "__create__";
const showSearch = ref(false);

const filteredOptions = computed(() => {
  if (!props.searchable || !keyword.value.trim()) {
    return props.options;
  }
  const lower = keyword.value.trim().toLowerCase();
  return props.options.filter((opt) => {
    const label = formatLabel(opt).toLowerCase();
    return label.includes(lower);
  });
});

function formatLabel(opt: OptionLike): string {
  if (props.formatter) return props.formatter(opt);
  const raw = opt[props.labelKey];
  return typeof raw === "string" ? raw : String(raw ?? "");
}

function onChange(event: Event) {
  const target = event.target as HTMLSelectElement;
  const val = target.value;

  if (val === createSentinel && props.allowCreate) {
    // 触发创建事件，并回退选择
    emit("create");
    target.value = String(props.modelValue ?? props.emptyValue);
    return;
  }

  // 根据当前 model 的类型做轻微转换
  if (typeof props.modelValue === "number") {
    const num = Number(val);
    emit("update:modelValue", Number.isNaN(num) ? props.emptyValue : num);
  } else {
    emit("update:modelValue", val);
  }
}

function onFocus() {
  if (props.searchable) {
    showSearch.value = true;
  }
}

watch(
  () => props.options,
  () => {
    // 选项变化时，保持关键字不过期
  }
);
</script>

<style scoped>
.smart-select {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.smart-select-search {
  flex: 1;
}

.smart-select-input {
  width: 100%;
  border-radius: 4px;
  border: 1px solid rgba(160, 155, 140, 0.4);
  background: #050c18;
  color: var(--lol-text-main);
  font-size: 12px;
  padding: 4px 6px;
}

.smart-select-native {
  width: 100%;
  background: linear-gradient(180deg, #0b1630, #050c18);
  border-radius: 4px;
  border: 1px solid rgba(160, 155, 140, 0.4);
  color: var(--lol-text-main);
  padding: 4px 6px;
  font-size: 12px;
}
</style>


