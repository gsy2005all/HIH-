<template>
  <div class="cg-page">
    <video v-if="!videoError && videoSrc" class="cg-video" :src="videoSrc" autoplay muted loop @error="videoError = true" />
    <div v-else class="cg-bg">
      <h1>枭塔外贸远征</h1>
      <p>CG视频待添加</p>
    </div>
    <!-- 故事浮层 -->
    <div v-if="!storyComplete" class="story-overlay">
      <div class="story-panel" :key="currentStoryIndex">
        <p class="story-text">{{ storyPanels[currentStoryIndex] }}</p>
        <div class="story-dots">
          <span v-for="(_, idx) in storyPanels" :key="idx" class="dot" :class="{ active: idx === currentStoryIndex }" />
        </div>
      </div>
    </div>
    <button class="skip-btn" @click="skip">跳过CG</button>
    <button v-if="showEnter" class="enter-btn" @click="enter">进入游戏</button>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCommonStore } from '@/store/common'

const router = useRouter()
const common = useCommonStore()

const showEnter = ref(false)
const videoError = ref(false)
const videoSrc = ref('')
const currentStoryIndex = ref(0)
const storyComplete = ref(false)
let storyTimer: ReturnType<typeof setInterval> | null = null

const storyPanels = [
  '在一家外贸公司，一位雇主正遭受职场霸凌者的欺压与勒索...',
  '走投无路的雇主决定聘请两位管理层精英，保护自己免受侵害...',
  '作为公司管理层，你们将调动员工的技能卡牌，击败霸凌者！',
  '注意：雇主的性格特质每回合可能成为助力，也可能添乱...',
]

function advanceStory() {
  if (currentStoryIndex.value < storyPanels.length - 1) {
    currentStoryIndex.value++
  } else {
    storyComplete.value = true
    showEnter.value = true
    if (storyTimer) clearInterval(storyTimer)
  }
}

onMounted(() => {
  try {
    videoSrc.value = new URL('@/assets/cg/opening.mp4', import.meta.url).href
  } catch {
    videoError.value = true
  }
  storyTimer = setInterval(advanceStory, 3000)
})

onUnmounted(() => {
  if (storyTimer) clearInterval(storyTimer)
})

function skip() {
  if (storyTimer) clearInterval(storyTimer)
  storyComplete.value = true
  common.cgPlaying = false
  router.push('/login')
}

function enter() {
  common.cgPlaying = false
  router.push('/login')
}
</script>

<style scoped>
.cg-page {
  position: relative;
  width: 100%;
  height: 100%;
  overflow: hidden;
}
.cg-video {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.cg-bg {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, var(--color-bg-base), var(--color-bg-elevated));
  color: var(--color-text-primary);
}
.cg-bg h1 {
  font-size: var(--text-5xl);
  margin-bottom: var(--space-4);
  font-weight: var(--weight-bold);
  color: var(--color-accent);
}
.cg-bg p {
  font-size: var(--text-lg);
  color: var(--color-text-secondary);
}

/* 故事浮层 */
.story-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.6);
  backdrop-filter: blur(4px);
  z-index: 5;
}
.story-panel {
  text-align: center;
  max-width: 600px;
  padding: var(--space-10);
  background: var(--color-surface-02);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--radius-xl);
  animation: fadeIn 0.5s ease;
}
.story-text {
  font-size: var(--text-2xl);
  color: var(--color-text-primary);
  line-height: 1.8;
  font-weight: var(--weight-medium);
}
.story-dots {
  display: flex;
  justify-content: center;
  gap: var(--space-2);
  margin-top: var(--space-6);
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: var(--radius-full);
  background: var(--color-text-disabled);
  transition: background var(--transition-fast);
}
.dot.active {
  background: var(--color-accent);
  width: 24px;
  border-radius: 4px;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

.skip-btn, .enter-btn {
  position: absolute;
  right: var(--space-6);
  bottom: var(--space-6);
  padding: var(--space-3) var(--space-6);
  border: 1px solid var(--color-border-default);
  border-radius: var(--radius-md);
  cursor: pointer;
  font-size: var(--text-md);
  color: var(--color-text-primary);
  background: var(--color-surface-02);
  backdrop-filter: blur(6px);
  transition: all var(--transition-fast);
  z-index: 10;
}
.skip-btn:hover, .enter-btn:hover {
  background: var(--color-surface-hover);
  border-color: var(--color-accent);
}
.enter-btn {
  right: var(--space-6);
  bottom: 80px;
}
</style>
