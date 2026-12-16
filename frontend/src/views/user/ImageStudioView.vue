<template>
  <AppLayout>
    <!-- 图像工坊为独立静态子应用，通过同源 iframe 内嵌，复用站点布局与登录守卫。 -->
    <div class="-m-4 h-[calc(100vh-4rem)] md:-m-6 lg:-m-8">
      <iframe
        class="block h-full w-full border-0 bg-white dark:bg-dark-950"
        src="/image-studio/studio.html"
        title="图像工坊"
      />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
</script>
