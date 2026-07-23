<template>
  <div class="app-shell">
    <router-view v-slot="{ Component }">
      <transition name="page-fade" mode="out-in">
        <component :is="Component" />
      </transition>
    </router-view>
  </div>
</template>

<style lang="scss">
.app-shell {
  width: 100%;
  height: 100%;
  background: var(--color-bg-base);
  color: var(--color-text-primary);
}
</style>
