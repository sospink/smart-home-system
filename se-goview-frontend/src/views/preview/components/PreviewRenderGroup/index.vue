<template>
  <div
    :class="animationsClass(groupData.styles?.animations)"
    :style="{
      ...getSizeStyle(groupData.attr),
      ...getFilterStyle(groupData.styles),
    }"
  >
    <div
      class="chart-item"
      v-for="item in groupData.groupList"
      :class="[
        animationsClass(item.styles?.animations),
        { 'platform-echarts-panel': isPlatformEcharts(item) }
      ]"
      :key="item.id"
      :style="{
      ...getComponentAttrStyle(item.attr, groupIndex),
      ...getStatusStyle(item.status),
      ...getPreviewConfigStyle(item.preview),
      ...getBlendModeStyle(item.styles) as any
    }"
    >
      <component
        :is="item.chartConfig.chartKey"
        :id="item.id"
        :chartConfig="item"
        :themeSetting="themeSetting"
        :themeColor="themeColor"
        :style="{
          ...getSizeStyle(item.attr),
          ...getFilterStyle(item.styles),
          ...getTransformStyle(item.styles)
        }"
        v-on="useLifeHandler(item)"
      ></component>
    </div>
  </div>
</template>

<script setup lang="ts">
import { PropType } from 'vue'
import { ChartFrameEnum, CreateComponentGroupType, CreateComponentType } from '@/packages/index.d'
import { animationsClass, getFilterStyle, getTransformStyle, getBlendModeStyle } from '@/utils'
import { getSizeStyle, getComponentAttrStyle, getStatusStyle, getPreviewConfigStyle } from '../../utils'
import { useLifeHandler } from '@/hooks'

const props = defineProps({
  groupData: {
    type: Object as PropType<CreateComponentGroupType>,
    required: true
  },
  themeSetting: {
    type: Object,
    required: true
  },
  themeColor: {
    type: Object,
    required: true
  },
  groupIndex: {
    type: Number,
    required: true
  }
})

const isPlatformEcharts = (item: CreateComponentType) => {
  return item.chartConfig.chartFrame === ChartFrameEnum.ECHARTS && item.request.platformDataSource?.enabled === true
}
</script>

<style lang="scss" scoped>
.chart-item {
  position: absolute;
}

.platform-echarts-panel {
  overflow: hidden;
  border: 1px solid rgba(74, 144, 226, 0.28);
  border-radius: 4px;
  background: linear-gradient(180deg, rgba(17, 43, 82, 0.82), rgba(7, 23, 46, 0.74));
  box-shadow: inset 0 1px 0 rgba(100, 205, 255, 0.06);
}
</style>
