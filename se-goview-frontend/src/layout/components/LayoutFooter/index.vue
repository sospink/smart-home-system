<template>
  <div class="go-footer">
    <slot>
      <n-text depth="3">GoView 大屏设计器 · MIT License</n-text>
    </slot>
  </div>
</template>

<style lang="scss" scoped>
@include go(footer) {
  display: flex;
  justify-content: center;
  align-items: center;
  width: 100%;
  padding: 0 40px;
  height: $--footer-height;
}
</style>
