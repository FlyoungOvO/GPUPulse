export LC_ALL=C
PATH="$PATH:/usr/local/nvidia/bin:/usr/bin:/bin"
export PATH
printf '__GPU_METRICS__\n'
nvidia-smi --query-gpu=index,uuid,name,utilization.gpu,memory.used,memory.total,temperature.gpu,power.draw,power.limit --format=csv,noheader,nounits || exit $?
# Check the query before the pipeline: an unreadable process list must
# never turn a low-utilization device into an apparently free one.
rows=$(nvidia-smi --query-compute-apps=gpu_uuid,pid,process_name,used_gpu_memory --format=csv,noheader,nounits) || exit $?
printf '\n__GPU_PROCESSES__\n'
[ -n "$rows" ] || exit 0
{
  ps -eo pid=,user:32= 2>/dev/null || ps -eo pid=,user=
  printf '__NVIDIA_PROCESS_ROWS__\n%s\n' "$rows"
} | awk '
  BEGIN { OFS = "\t" }
  $0 == "__NVIDIA_PROCESS_ROWS__" { gpu = 1; FS = ", *"; next }
  !gpu { owners[$1] = $2; next }
  /^No running processes found\.?$/ || /^[[:space:]]*$/ { next }
  NF < 4 { print "Invalid nvidia-smi process row" > "/dev/stderr"; exit 1 }
  NF >= 4 {
    name = $3
    for (i = 4; i < NF; i++) name = name "," $i
    print $1, $2, (owners[$2] ? owners[$2] : "?"), name, $NF
  }
'
