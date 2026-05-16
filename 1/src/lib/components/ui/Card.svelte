<script lang="ts">
  let { children, class: className = '' } = $props();
</script>

<div class="bg-card border border-border rounded-xl shadow-sm overflow-hidden {className}">
  {@render children()}
</div>
