<script lang="ts">
  let { 
    yesPercentage = 50,
    noPercentage = 50,
    class: className = ''
  } = $props();
</script>

<div class="w-full flex h-2 rounded-full overflow-hidden bg-border {className}">
  <div 
    class="bg-success transition-all duration-500 ease-in-out" 
    style="width: {yesPercentage}%"
    title="Yes: {yesPercentage}%"
  ></div>
  <div 
    class="bg-danger transition-all duration-500 ease-in-out" 
    style="width: {noPercentage}%"
    title="No: {noPercentage}%"
  ></div>
</div>
