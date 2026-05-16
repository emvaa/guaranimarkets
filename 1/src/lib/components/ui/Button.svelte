<script lang="ts">
  let { 
    type = 'button',
    variant = 'primary', // primary, secondary, outline, danger
    size = 'md', // sm, md, lg
    class: className = '',
    disabled = false,
    onclick,
    children
  } = $props();

  const baseStyles = 'inline-flex items-center justify-center font-medium rounded-md transition-colors disabled:opacity-50 disabled:pointer-events-none';
  
  const variants = {
    primary: 'bg-success text-background hover:bg-success/90',
    secondary: 'bg-card text-foreground hover:bg-card-hover border border-border',
    outline: 'border border-success text-success hover:bg-success/10',
    danger: 'bg-danger text-background hover:bg-danger/90'
  };

  const sizes = {
    sm: 'h-8 px-3 text-xs',
    md: 'h-10 px-4 py-2 text-sm',
    lg: 'h-12 px-6 text-base'
  };
</script>

<button
  {type}
  class="{baseStyles} {variants[variant]} {sizes[size]} {className}"
  {disabled}
  {onclick}
>
  {@render children()}
</button>
