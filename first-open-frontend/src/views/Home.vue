<script setup>
import { onMounted } from 'vue'
import HeaderNav from '@/components/HeaderNav.vue'

const lines = [
  'I am because you are',
  'To be or not to be',
  'I think therefore i am',
  'Let it be',
]

onMounted(() => {
  const elements = document.querySelectorAll('.reveal')
  const observer = new IntersectionObserver(
    entries => {
      entries.forEach(entry => {
        if (entry.isIntersecting) {
          entry.target.classList.add('visible')
        }
      })
    },
    { threshold: 0.3 }
  )
  elements.forEach(el => observer.observe(el))
})
</script>

<template>
  <div class="home">
    <el-header class="fixed-header"><HeaderNav /></el-header>
    <div class="scroll-hint">
      <span>Scroll</span>
      <i class="arrow" />
    </div>
    <section v-for="(text, i) in lines" :key="i" class="section">
      <div class="reveal neon-text">{{ text }}</div>
    </section>
  </div>
</template>

<style scoped>
.home {
  background: #000;
  min-height: 100vh;
  padding-top: 60px; /* 预留头部高度 */
}
.fixed-header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 10;
}
.section {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
}
.section::before {
  content: '';
  position: absolute;
  inset: 0;
  background:
    radial-gradient(2px 2px at 20% 30%, rgba(255,255,255,0.15), transparent 60%),
    radial-gradient(1.5px 1.5px at 70% 80%, rgba(255,255,255,0.12), transparent 60%),
    radial-gradient(1.3px 1.3px at 40% 60%, rgba(255,255,255,0.10), transparent 60%),
    linear-gradient(180deg, rgba(0,0,0,0.95) 0%, rgba(0,0,0,0.95) 100%);
  filter: brightness(0.9);
}
.reveal {
  opacity: 0;
  transform: translateY(40px) scale(0.98);
  filter: blur(8px);
  transition: opacity 900ms ease, transform 900ms cubic-bezier(0.22, 1, 0.36, 1), filter 900ms ease;
}
.visible {
  opacity: 1;
  transform: translateY(0) scale(1);
  filter: blur(0);
}
.neon-text {
  color: #fff;
  font-weight: 700;
  text-align: center;
  letter-spacing: 0.04em;
  font-size: clamp(32px, 6vw, 72px);
  text-shadow:
    0 0 6px rgba(255, 255, 255, 0.2),
    0 0 14px rgba(64, 158, 255, 0.35),
    0 0 24px rgba(64, 158, 255, 0.5),
    0 0 40px rgba(103, 194, 58, 0.25);
  animation: glowPulse 3.6s ease-in-out infinite;
  will-change: filter, transform, text-shadow;
}
@keyframes glowPulse {
  0%, 100% { text-shadow:
    0 0 6px rgba(255, 255, 255, 0.2),
    0 0 14px rgba(64, 158, 255, 0.35),
    0 0 24px rgba(64, 158, 255, 0.5),
    0 0 40px rgba(103, 194, 58, 0.25);
  }
  50% { text-shadow:
    0 0 10px rgba(255, 255, 255, 0.25),
    0 0 22px rgba(64, 158, 255, 0.5),
    0 0 36px rgba(64, 158, 255, 0.6),
    0 0 56px rgba(103, 194, 58, 0.35);
  }
}
.scroll-hint {
  position: fixed;
  bottom: 24px;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  align-items: center;
  gap: 8px;
  color: #9aa0a6;
  font-size: 12px;
  opacity: 0.9;
  pointer-events: none;
}
.scroll-hint .arrow {
  width: 10px;
  height: 10px;
  border: solid #9aa0a6;
  border-width: 0 2px 2px 0;
  transform: rotate(45deg);
  animation: bounce 1.6s infinite;
}
@keyframes bounce {
  0%, 100% { transform: translateY(0) rotate(45deg); opacity: 0.8; }
  50% { transform: translateY(6px) rotate(45deg); opacity: 1; }
}
</style>