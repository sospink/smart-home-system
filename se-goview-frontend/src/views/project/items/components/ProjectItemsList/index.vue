<template>
  <div class="go-items-list">
    <!-- 加载 -->
    <div v-if="loading" class="list-state">
      <go-loading></go-loading>
    </div>
    <n-result
      v-else-if="errorMessage"
      class="list-state"
      status="error"
      title="项目列表加载失败"
      :description="errorMessage"
    >
      <template #footer>
        <n-button type="primary" @click="fetchList">重新加载</n-button>
      </template>
    </n-result>
    <n-empty v-else-if="list.length === 0" class="list-state" description="暂无大屏项目" />
    <!-- 列表 -->
    <div v-else>
      <n-grid :x-gap="20" :y-gap="20" cols="2 s:2 m:3 l:4 xl:4 xxl:4" responsive="screen">
        <n-grid-item v-for="item in list" :key="item.id">
          <project-items-card
            :cardData="item"
            @preview="previewHandle"
            @resize="resizeHandle"
            @delete="deleteHandle(item)"
            @release="releaseHandle(item)"
            @edit="editHandle"
          ></project-items-card>
        </n-grid-item>
      </n-grid>
    </div>

    <!-- 分页 -->
    <div v-if="!loading && !errorMessage && paginat.count > paginat.limit" class="list-pagination">
      <n-pagination
        :page="paginat.page"
        :page-size="paginat.limit"
        :item-count="paginat.count"
        :page-sizes="[12, 24, 36, 48]"
        @update:page="changePage"
        @update:page-size="changeSize"
        show-size-picker
      />
    </div>
  </div>

  <!-- model -->
  <project-items-modal-card
    v-if="modalData"
    :modalShow="modalShow"
    :cardData="modalData"
    @close="closeModal"
    @edit="editHandle"
  ></project-items-modal-card>
</template>

<script setup lang="ts">
import { ProjectItemsCard } from '../ProjectItemsCard/index'
import { ProjectItemsModalCard } from '../ProjectItemsModalCard/index'
import { useModalDataInit } from './hooks/useModal.hook'
import { useDataListInit } from './hooks/useData.hook'

const { modalData, modalShow, closeModal, previewHandle, resizeHandle, editHandle } = useModalDataInit()
const {
  loading,
  errorMessage,
  paginat,
  list,
  fetchList,
  changeSize,
  changePage,
  releaseHandle,
  deleteHandle
} = useDataListInit()
</script>

<style lang="scss" scoped>
$contentHeight: 250px;
@include go('items-list') {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  min-height: calc(100vh - #{$--header-height} - 40px - 2px);
  .list-state {
    min-height: calc(100vh - #{$--header-height} - 120px);
    @extend .go-flex-center;
  }
  .list-content {
    position: relative;
    height: $contentHeight;
  }
  .list-pagination {
    display: flex;
    justify-content: flex-end;
    margin-top: 20px;
  }
}
</style>
