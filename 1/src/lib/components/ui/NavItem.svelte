<script lang="ts">
  let { href, active = false, children } = $props();
</script>

<a
  {href}
  class="px-4 py-2 rounded-md font-medium text-sm transition-colors duration-200
  {active ? 'bg-card text-foreground' : 'text-muted hover:text-foreground hover:bg-card-hover'}"
>
  {@render children()}
</a>
