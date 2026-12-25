<template>
  <TagOptionSelect
    :model-value="modelValue"
    :server-id="serverId"
    :exclude-tag="excludeTag"
    :placeholder="placeholder"
    @update:model-value="$emit('update:modelValue', $event)"
    @change="$emit('change', $event)"
  />
</template>

<script setup>
import TagOptionSelect from './TagOptionSelect.vue'

// Detour 引用选择 = Tag Options 选择器（1.15.0-beta.5 起支持 exit_node / peer 附加选项）。
defineProps({
  modelValue: { type: [String, Object], default: '' },
  serverId: { type: Number, default: 0 },
  // 排除自身 tag（出站 detour 到自己会死循环）
  excludeTag: { type: String, default: '' },
  placeholder: { type: String, default: '' },
})
defineEmits(['update:modelValue', 'change'])
</script>
