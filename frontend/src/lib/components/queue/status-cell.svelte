<script lang="ts">
  import { t } from '$lib/stores/i18n';
  
  interface Props {
    status: 'pending' | 'printing' | 'done' | 'error';
  }

  let { status }: Props = $props();
  
  function getStatusText(status: string): string {
    switch(status) {
      case 'pending': return $t.statusPending;
      case 'printing': return $t.statusPrinting;
      case 'done': return $t.statusDone;
      case 'error': return $t.statusError;
      default: return status;
    }
  }
</script>

<span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium capitalize select-none
  {status === 'done' ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-300' : 
   status === 'printing' ? 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-300' :
   status === 'error' ? 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-300' :
   'bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-300'}">
  {getStatusText(status)}
</span>
