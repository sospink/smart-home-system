<template>
  <CollapseItem name="内容" :expanded="true">
    <SettingItemBox name="标题" :alone="true">
      <SettingItem name="主标题">
        <n-input v-model:value="optionData.title" size="small"></n-input>
      </SettingItem>
      <SettingItem name="副标题">
        <n-input v-model:value="optionData.subtitle" size="small"></n-input>
      </SettingItem>
    </SettingItemBox>
    <SettingItemBox name="联动记录" :alone="true">
      <SettingItem>
        <n-input
          v-model:value="datasetText"
          type="textarea"
          size="small"
          placeholder="请输入 JSON 数组"
          :autosize="{ minRows: 8, maxRows: 14 }"
        ></n-input>
      </SettingItem>
    </SettingItemBox>
  </CollapseItem>
</template>

<script setup lang="ts">
import { PropType, ref, watch } from 'vue'
import { CollapseItem, SettingItemBox, SettingItem } from '@/components/Pages/ChartItemSetting'

const props = defineProps({
  optionData: {
    type: Object as PropType<any>,
    required: true
  }
})

const datasetText = ref('')

watch(
  () => props.optionData.dataset,
  newData => {
    datasetText.value = JSON.stringify(newData ?? [], null, 2)
  },
  {
    deep: true,
    immediate: true
  }
)

watch(datasetText, newValue => {
  try {
    const parsed = JSON.parse(newValue)
    if (Array.isArray(parsed)) {
      props.optionData.dataset = parsed
    }
  } catch (error) {
    // 配置区允许输入中间态，这里不打断用户输入
  }
})
</script>
