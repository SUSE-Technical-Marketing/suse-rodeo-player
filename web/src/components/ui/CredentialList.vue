<script setup lang="ts">
import type { Credential } from "@/api/types";
import CopyButton from "./CopyButton.vue";

defineProps<{ credentials: Credential[] }>();

const rows = (c: Credential) => [
  { name: "User", value: c.user },
  { name: "Password", value: c.password },
];
</script>

<template>
  <div class="creds">
    <div v-for="c in credentials" :key="c.label" class="c">
      <b>{{ c.label }}</b>
      <div v-for="row in rows(c)" :key="row.name" class="kv">
        <span>{{ row.name }}</span>
        <code>{{ row.value }}</code>
        <CopyButton :text="row.value" :label="`Copy the ${row.name.toLowerCase()}`" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.creds { display: grid; gap: 12px; }
.creds .c { display: grid; gap: 4px; }
.creds .c b { font-size: 13px; }
.creds .kv { display: grid; grid-template-columns: 72px minmax(0, 1fr) auto; align-items: center; gap: 6px;
  font-size: 13px; }
.creds .kv span:first-child { color: var(--ink-2); }
.creds .kv code { font-family: var(--mono); background: var(--sunk); border-radius: 4px; padding: 2px 6px;
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
