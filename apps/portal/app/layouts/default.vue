<template>
  <div>
    <a href="#main-content" class="skip">Skip to content</a>
    <PortalHeader />
    <main id="main-content" class="site-main" tabindex="-1"><slot /></main>
    <PortalFooter />
  </div>
</template>
