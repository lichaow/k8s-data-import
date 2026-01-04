<template>
  <div class="app-container">
    <header class="app-header">
      <div class="logo">
        <el-icon class="logo-icon"><Connection /></el-icon>
        <span class="logo-text">K8s File Sync</span>
      </div>
      <nav class="nav-links">
        <router-link to="/" class="nav-link">
          <el-icon><Monitor /></el-icon>
          <span>资源浏览</span>
        </router-link>
        <router-link to="/sync" class="nav-link">
          <el-icon><Upload /></el-icon>
          <span>文件同步</span>
        </router-link>
      </nav>
    </header>
    
    <main class="app-main">
      <router-view v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </main>
    
    <footer class="app-footer">
      <span>K8s File Sync Manager © 2024</span>
    </footer>
  </div>
</template>

<script setup>
</script>

<style lang="scss" scoped>
.app-container {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 32px;
  height: 64px;
  background: rgba(30, 41, 59, 0.8);
  backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--border-color);
  position: sticky;
  top: 0;
  z-index: 100;
}

.logo {
  display: flex;
  align-items: center;
  gap: 12px;
  
  .logo-icon {
    font-size: 28px;
    color: var(--primary-color);
  }
  
  .logo-text {
    font-family: var(--font-mono);
    font-size: 20px;
    font-weight: 600;
    background: linear-gradient(135deg, var(--primary-color), var(--accent-color));
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }
}

.nav-links {
  display: flex;
  gap: 8px;
}

.nav-link {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 20px;
  border-radius: 8px;
  text-decoration: none;
  color: var(--text-secondary);
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s ease;
  
  &:hover {
    color: var(--text-primary);
    background: var(--bg-tertiary);
  }
  
  &.router-link-active {
    color: var(--primary-color);
    background: rgba(14, 165, 233, 0.15);
  }
}

.app-main {
  flex: 1;
  padding: 32px;
  max-width: 1400px;
  width: 100%;
  margin: 0 auto;
}

.app-footer {
  padding: 20px;
  text-align: center;
  color: var(--text-muted);
  font-size: 13px;
  border-top: 1px solid var(--border-color);
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>

