<script setup>
import { onSlideEnter, onSlideLeave, useSlideContext } from '@slidev/client'
import { ref, onUnmounted, onMounted } from 'vue'

const { $nav } = useSlideContext()
const player = ref(null)
const showing = ref(false)
function stop() {
  player.value?.pause()
  showing.value = false
}
function replay() {
  const video = player.value
  if (!video || document.hidden) return
  showing.value = true
  video.currentTime = 0
  video.play().catch(stop)
}
function visibility() {
  if (document.hidden) stop()
}
onMounted(() => document.addEventListener('visibilitychange', visibility))
onUnmounted(() => document.removeEventListener('visibilitychange', visibility))
onSlideEnter(stop)
onSlideLeave(stop)
</script>
<template>
  <div class="stage">
    <img v-show="!showing" src="/open.png" alt="Build 02 has no access cable." />
    <video
      v-show="showing"
      ref="player"
      playsinline
      muted
      preload="none"
      src="/review.mp4"
      aria-label="C17 moves from A08 to B08"
      @ended="stop"
      @error="stop"
    />
    <button
      type="button"
      @keydown.right.prevent.stop="$nav.next()"
      @keydown.left.prevent.stop="$nav.prev()"
      @click.stop="showing ? stop() : replay()"
    >
      {{ showing ? 'Show open circuit' : 'Replay cable move' }}
    </button>
  </div>
</template>
