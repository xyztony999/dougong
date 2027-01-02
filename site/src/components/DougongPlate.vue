<script setup lang="ts">
/**
 * 首页装饰图形：斗拱立面线稿图版（对应「斗拱」木构承托体系；纯装饰，无外部资源、无文本语义）。
 * 颜色全部走 CSS 令牌（见 base.css 的 .plate-* 类与 tokens.css 的 --site-plate-*）。
 */
</script>

<template>
  <svg class="plate-svg" viewBox="0 0 420 340" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
    <!-- 图纸基准线与尺寸线 -->
    <g class="plate-dim">
      <line x1="24" y1="48" x2="24" y2="300" />
      <line x1="18" y1="48" x2="30" y2="48" />
      <line x1="18" y1="300" x2="30" y2="300" />
      <line x1="42" y1="28" x2="378" y2="28" />
      <line x1="42" y1="22" x2="42" y2="34" />
      <line x1="378" y1="22" x2="378" y2="34" />
      <line x1="396" y1="48" x2="396" y2="300" />
      <line x1="390" y1="48" x2="402" y2="48" />
      <line x1="390" y1="300" x2="402" y2="300" />
      <line x1="210" y1="38" x2="210" y2="306" class="plate-axis" />
      <line x1="140" y1="300" x2="280" y2="300" class="plate-ground" />
    </g>

    <!-- 梁（顶部屋面荷载） -->
    <rect x="42" y="48" width="336" height="16" rx="2" class="plate-fill" />
    <!-- 第一跳：四斗 -->
    <rect x="91" y="64" width="38" height="22" rx="2" class="plate-block" />
    <rect x="161" y="64" width="38" height="22" rx="2" class="plate-block" />
    <rect x="231" y="64" width="38" height="22" rx="2" class="plate-block" />
    <rect x="301" y="64" width="38" height="22" rx="2" class="plate-block" />
    <!-- 第一跳横拱 -->
    <rect x="64" y="86" width="292" height="18" rx="2" class="plate-arm" />
    <!-- 第二跳：三斗 -->
    <rect x="111" y="104" width="38" height="24" rx="2" class="plate-block" />
    <rect x="191" y="104" width="38" height="24" rx="2" class="plate-accent" />
    <rect x="271" y="104" width="38" height="24" rx="2" class="plate-block" />
    <!-- 第二跳横拱 -->
    <rect x="86" y="128" width="248" height="18" rx="2" class="plate-arm" />
    <!-- 第三跳：两斗 -->
    <rect x="143" y="146" width="38" height="24" rx="2" class="plate-block" />
    <rect x="239" y="146" width="38" height="24" rx="2" class="plate-block" />
    <!-- 第三跳横拱 -->
    <rect x="118" y="170" width="184" height="18" rx="2" class="plate-arm" />
    <!-- 栌斗 -->
    <rect x="168" y="188" width="84" height="26" rx="2" class="plate-fill" />
    <!-- 柱（服务器机架） -->
    <rect x="192" y="214" width="36" height="86" rx="2" class="plate-column" />
    <line x1="198" y1="232" x2="222" y2="232" class="plate-slot" />
    <line x1="198" y1="244" x2="222" y2="244" class="plate-slot" />
    <line x1="198" y1="256" x2="222" y2="256" class="plate-slot" />

    <!-- 节点 -->
    <g class="plate-node">
      <circle cx="210" cy="96" r="2.4" />
      <circle cx="210" cy="138" r="2.4" />
      <circle cx="210" cy="180" r="2.4" />
      <circle cx="210" cy="201" r="2.4" />
    </g>

    <!-- 朱砂印章 -->
    <g class="plate-seal">
      <rect x="340" y="248" width="46" height="46" rx="5" />
      <text x="363" y="280" text-anchor="middle">拱</text>
    </g>
  </svg>
</template>
