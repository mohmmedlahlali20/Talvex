<script setup lang="ts">
useSeoMeta({title:'Draft privacy notice'})
</script>
<template>
  <article class="wrap narrow page doc-content">
    <p class="eyeline">Draft policy</p>
    <h1>Sandbox privacy</h1>
    <h2>What Talvex stores</h2>
    <p>Key issuance does not request a name or email. Talvex records a key lookup ID, a cryptographic token hash, scope, status, expiry and last-use information. The full key is returned once. IP addresses are processed to enforce issuance limits and the database stores a keyed, day-scoped fingerprint for that purpose.</p>
    <h2>Usage and retention</h2>
    <p>Talvex keeps request counts and sanitized error codes. Scheduled cleanup removes issuance counters after their window plus one day, other counters after their window plus seven days, and key records 30 days after expiry or revocation. Infrastructure operators may retain separate access logs.</p>
    <h2>Browser data</h2>
    <p>The theme preference is stored in a cookie. The playground keeps your entered key in page memory. Use the revocation form to disable a key.</p>
  </article>
</template>
