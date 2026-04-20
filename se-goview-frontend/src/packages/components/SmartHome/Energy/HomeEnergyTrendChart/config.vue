<template>
  <global-setting :optionData="optionData"></global-setting>
  <CollapseItem name="标题" :expanded="true">
    <SettingItemBox name="文案" :alone="true">
      <SettingItem name="主标题">
        <n-input v-model:value="optionData.title.text" size="small"></n-input>
      </SettingItem>
      <SettingItem name="副标题">
        <n-input v-model:value="optionData.title.subtext" size="small"></n-input>
      </SettingItem>
    </SettingItemBox>
  </CollapseItem>
</template>

<script setup lang="ts">
import { PropType } from 'vue'
import type { GlobalThemeJsonType } from '@/settings/chartThemes/index'
import { GlobalSetting, CollapseItem, SettingItemBox, SettingItem } from '@/components/Pages/ChartItemSetting'

defineProps({
  optionData: {
    type: Object as PropType<GlobalThemeJsonType>,
    required: true
  }
})
</script>
