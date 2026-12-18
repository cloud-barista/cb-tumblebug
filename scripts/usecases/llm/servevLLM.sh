#!/bin/bash

# This script starts the vLLM OpenAI-compatible API server with a specified model.
# It handles checking for existing servers, stopping them if needed, and health checks.
#
# Usage:
#   curl -fsSL <url> | bash -s -- <model_name> [host] [port]
#   bash servevLLM.sh <model_name> [host] [port]
#
# Arguments:
#   model_name  - Required. The HuggingFace model name (e.g., "Qwen/Qwen2.5-1.5B-Instruct")
#   host        - Optional. Host to bind to (default: 0.0.0.0)
#   port        - Optional. Port to listen on (default: 8000)
#
# Examples:
#   bash servevLLM.sh Qwen/Qwen2.5-1.5B-Instruct
#   bash servevLLM.sh meta-llama/Llama-3.2-3B-Instruct 0.0.0.0 8080

# Ensure script runs with bash
if [ -z "$BASH_VERSION" ]; then
  if [ ! -t 0 ]; then
    echo "Error: This script requires bash. Please use:"
    echo "  curl -fsSL <url> | bash -s -- <model_name>"
    exit 1
  else
    exec /bin/bash "$0" "$@"
  fi
fi

# =========================================================
# Argument Parsing (named parameters with backward compat)
# =========================================================
MODEL_NAME=""
HOST="0.0.0.0"
PORT="8000"
# Open WebUI sends tool_choice="auto" on every chat request. With tool calling off, vLLM
# rejects it outright - "auto tool choice requires --enable-auto-tool-choice and
# --tool-call-parser to be set" - and the chat window shows that error instead of a reply.
# On by default, because that is what the common client expects.
ENABLE_TOOLS="true"
TOOL_PARSER=""
USER_SET_TOOL_PARSER="false"
HF_TOKEN="${HF_TOKEN:-}"  # inherit from env if already set (avoids CLI arg exposure)
GPU_UTIL=""               # empty = vLLM default (~0.9)
CTX_LEN=""                # empty = auto-fit to GPU VRAM (or model default on older vLLM)
API_KEY=""
TP_SIZE=""                # empty = use every GPU on the VM
CHECK_ONLY="false"
ENFORCE_EAGER="auto"      # auto (default: nvidia=on, amd=off) | true | false
FORCE_RESTART="false"

usage() {
  echo "Usage: bash servevLLM.sh --model MODEL [OPTIONS]"
  echo ""
  echo "Required:"
  echo "  --model MODEL       HuggingFace model name"
  echo ""
  echo "Options:"
  echo "  --host HOST         Bind address (default: 0.0.0.0)"
  echo "  --port PORT         Server port (default: 8000)"
  echo "  --hf-token TOKEN    HuggingFace token for gated models"
  echo "  --gpu-util FLOAT    GPU memory utilization 0.0-1.0 (default: vLLM default)"
  echo "  --ctx-len N         Max context length / max-model-len (default: auto-fit to GPU VRAM)"
  echo "  --api-key KEY       API key for the vLLM server (default: none)"
  echo "  --tp N              Tensor parallel size / GPUs to use (default: all GPUs on the VM)"
  echo "  --tool-parser NAME  Tool-call parser (default: guessed from the model name)"
  echo "  --no-tools          Do not enable tool calling"
  echo "  --enforce-eager     Force --enforce-eager on vLLM (NVIDIA or AMD)"
  echo "  --no-enforce-eager  Disable --enforce-eager (enable CUDA/HIP graphs)"
  echo "  --restart           Force restart even if the same model is running"
  echo "  --check-access      Only verify the model is reachable on HuggingFace, then exit"
  echo ""
  echo "Recommended models:"
  echo "  Qwen/Qwen2.5-1.5B-Instruct         (~3GB VRAM, ungated)"
  echo "  Qwen/Qwen2.5-7B-Instruct           (~15GB VRAM, ungated)"
  echo "  meta-llama/Llama-3.2-3B-Instruct   (~7GB VRAM, requires --hf-token)"
  exit "${1:-1}"
}

while [[ "$#" -gt 0 ]]; do
  case "$1" in
    --model)    MODEL_NAME="${2:?Error: --model requires a value}";    shift 2 ;;
    --host)     HOST="${2:?Error: --host requires a value}";           shift 2 ;;
    --port)     PORT="${2:?Error: --port requires a value}";           shift 2 ;;
    --hf-token) HF_TOKEN="${2?Error: --hf-token requires an argument}";  shift 2 ;;
    --gpu-util) GPU_UTIL="${2?Error: --gpu-util requires an argument}"; shift 2 ;;
    --ctx-len)  CTX_LEN="${2?Error: --ctx-len requires an argument}";   shift 2 ;;
    --api-key)  API_KEY="${2?Error: --api-key requires an argument}";   shift 2 ;;
    --tp)       TP_SIZE="${2:?Error: --tp requires a value}";           shift 2 ;;
    --tool-parser) TOOL_PARSER="${2?Error: --tool-parser requires an argument}"; USER_SET_TOOL_PARSER="true"; shift 2 ;;
    --no-tools) ENABLE_TOOLS="false";                                   shift 1 ;;
    --enforce-eager) ENFORCE_EAGER="true";                              shift 1 ;;
    --no-enforce-eager) ENFORCE_EAGER="false";                          shift 1 ;;
    --restart)  FORCE_RESTART="true";                                   shift 1 ;;
    --check-access) CHECK_ONLY="true";                                  shift 1 ;;
    -h|--help)  usage 0 ;;
    *)
      # Backward compatibility: treat first non-flag arg as model name
      if [ -z "$MODEL_NAME" ] && [[ "$1" != --* ]]; then
        MODEL_NAME="$1"; shift
      else
        echo "Error: Unknown parameter: $1"; usage
      fi
      ;;
  esac
done

if [ -z "$MODEL_NAME" ]; then
  echo "Error: --model is required."
  usage
fi

# huggingface.co is unreachable from some regions (e.g. Alibaba China); use the mirror there.
HF_ENDPOINT="${HF_ENDPOINT:-https://huggingface.co}"
if ! curl -s -o /dev/null -m 10 "$HF_ENDPOINT/api/models/gpt2" && curl -s -o /dev/null -m 10 https://hf-mirror.com/api/models/gpt2; then
  HF_ENDPOINT="https://hf-mirror.com"
  export HF_HUB_DISABLE_XET=1   # Xet CAS downloads bypass the mirror and fail with 401
  echo "huggingface.co unreachable; using $HF_ENDPOINT"
fi
export HF_ENDPOINT

# Fail fast when the model is gated, private or missing; vLLM otherwise spends minutes
# starting up before dying with a 401 traceback.
check_hf_access() {
  local model="$1" code
  [ -d "$model" ] && return 0
  local -a auth=()
  [ -n "$HF_TOKEN" ] && auth=(-H "Authorization: Bearer $HF_TOKEN")
  code=$(curl -s -o /dev/null -w '%{http_code}' -m 20 "${auth[@]}" \
    "$HF_ENDPOINT/api/models/${model}" 2>/dev/null) || return 0
  case "$code" in
    200) ;;
    404) echo "Error: model '$model' not found on HuggingFace (or private and the token has no access)."; return 1 ;;
    401) [ -n "$HF_TOKEN" ] && echo "Error: HuggingFace rejected the given token (--hf-token)." \
           || echo "Error: model '$model' not found on HuggingFace, or it requires a token (--hf-token)."; return 1 ;;
    *)   return 0 ;;
  esac
  code=$(curl -s -o /dev/null -w '%{http_code}' -m 20 -I "${auth[@]}" \
    "$HF_ENDPOINT/${model}/resolve/main/config.json" 2>/dev/null) || return 0
  case "$code" in
    401) echo "Error: '$model' is a gated model. Pass --hf-token with a HuggingFace token whose account was granted access."; return 1 ;;
    403) echo "Error: the HuggingFace token has no access to '$model'. Request access at https://huggingface.co/$model"; return 1 ;;
    *)   return 0 ;;
  esac
}

if [ "$CHECK_ONLY" = "true" ]; then
  check_hf_access "$MODEL_NAME" && echo "Model '$MODEL_NAME' is accessible on HuggingFace."
  exit $?
fi
check_hf_access "$MODEL_NAME" || exit 1

echo "=========================================="
echo "vLLM Model Serving"
echo "=========================================="
echo "Model: $MODEL_NAME"
echo "Host: $HOST"
echo "Port: $PORT"
echo ""

# Configuration
VENV_PATH="$HOME/venv_vllm"
LOG_FILE="$HOME/vllm-serve.log"
PID_FILE="$HOME/vllm-serve.pid"
MODEL_FILE="$HOME/vllm-serve.model"
HEALTH_CHECK_TIMEOUT=1800  # model download on a slow link can take well over 5 minutes
HEALTH_CHECK_INTERVAL=5   # Check every 5 seconds

# Detect GPU type
if command -v nvidia-smi >/dev/null 2>&1; then
  GPU_TYPE="nvidia"
elif command -v rocm-smi >/dev/null 2>&1; then
  GPU_TYPE="amd"
  export VLLM_TARGET_DEVICE=rocm
else
  echo "Error: No supported GPU found (nvidia-smi or rocm-smi required)."
  exit 1
fi
echo "GPU type: $GPU_TYPE"

# Check if venv exists
if [ ! -d "$VENV_PATH" ]; then
  echo "Error: vLLM virtual environment not found at $VENV_PATH"
  echo "Please run deployvLLM.sh first to install vLLM."
  exit 1
fi

# Activate virtual environment
echo "Activating virtual environment..."
# shellcheck disable=SC1091
. "$VENV_PATH/bin/activate"

# NVIDIA only: set CUDA_HOME and ensure nvcc is in PATH for FlashInfer JIT.
# FlashInfer's get_cuda_path() requires BOTH a valid cuda_home path AND nvcc in PATH.
# cuda-nvcc-12-X installs to /usr/local/cuda-12.X/ without updating PATH in the
# current SSH session, so we must find the versioned directory and add it manually.
if [ "$GPU_TYPE" = "nvidia" ] && [ -z "$CUDA_HOME" ]; then
  if [ -x /usr/local/cuda/bin/nvcc ]; then
    export CUDA_HOME=/usr/local/cuda
  else
    # Prefer versioned /usr/local/cuda-X.Y over system /usr/bin/nvcc (which may be
    # an older Ubuntu nvidia-cuda-toolkit build lacking matching headers).
    _nvcc_bin=$(ls /usr/local/cuda-*/bin/nvcc 2>/dev/null | sort -V | tail -1)
    if [ -x "$_nvcc_bin" ]; then
      export CUDA_HOME="$(dirname "$(dirname "$_nvcc_bin")")"
    elif command -v nvcc &>/dev/null; then
      export CUDA_HOME="$(dirname "$(dirname "$(command -v nvcc)")")"
    fi
  fi
  # Always add CUDA_HOME/bin to PATH regardless of which branch set it.
  # FlashInfer JIT requires both a valid CUDA_HOME path and nvcc findable via PATH.
  if [ -n "$CUDA_HOME" ] && [[ ":$PATH:" != *":$CUDA_HOME/bin:"* ]]; then
    export PATH="$CUDA_HOME/bin:$PATH"
  fi
  [ -n "$CUDA_HOME" ] && echo "CUDA_HOME: $CUDA_HOME"
fi

# Patch prometheus_fastapi_instrumentator routing.py — affects all GPU types.
# '_IncludedRouter' (Starlette ≥0.40, bundled with vLLM 0.23+) has no .path
# attribute and crashes every HTTP request.  Re-patching here is idempotent and
# covers the case where deployvLLM.sh was run before the patch was added.
ROUTING_FILE="$(python -c "import os, prometheus_fastapi_instrumentator as p; print(os.path.join(os.path.dirname(p.__file__), 'routing.py'))" 2>/dev/null || echo "")"
if [ -f "$ROUTING_FILE" ]; then
  sed -i 's/route_name = route\.path$/route_name = getattr(route, "path", None)/g' "$ROUTING_FILE"
fi

# Function to get the currently running model
get_running_model() {
  if [ -f "$MODEL_FILE" ] && [ -f "$PID_FILE" ]; then
    local pid
    pid=$(cat "$PID_FILE" 2>/dev/null)
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
      cat "$MODEL_FILE" 2>/dev/null
      return 0
    fi
  fi
  echo ""
  return 1
}

# Function to stop existing vLLM server
stop_vllm_server() {
  echo "Stopping existing vLLM server..."

  # Try PID file first (including child EngineCore/Worker processes)
  if [ -f "$PID_FILE" ]; then
    local pid children
    pid=$(cat "$PID_FILE" 2>/dev/null)
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
      echo "Stopping process $pid..."
      children=$(pgrep -P "$pid" 2>/dev/null || true)
      kill "$pid" $children 2>/dev/null || true
      sleep 2
      # Force kill if still running
      if kill -0 "$pid" 2>/dev/null || [ -n "$children" ]; then
        kill -9 "$pid" $children 2>/dev/null || true
        sleep 1
      fi
    fi
    rm -f "$PID_FILE"
  fi

  # Also try to find and kill any vllm processes on the same port (both 'vllm serve' and legacy api_server)
  local vllm_pids vllm_children=""
  vllm_pids=$(pgrep -f "(vllm serve|vllm\.entrypoints\.openai\.api_server).*--port $PORT" 2>/dev/null || true)
  if [ -n "$vllm_pids" ]; then
    echo "Found additional vLLM processes: $vllm_pids"
    for p in $vllm_pids; do
      vllm_children="$vllm_children $(pgrep -P "$p" 2>/dev/null || true)"
    done
    echo "$vllm_pids $vllm_children" | xargs -r kill 2>/dev/null || true
    sleep 2
    echo "$vllm_pids $vllm_children" | xargs -r kill -9 2>/dev/null || true
  fi

  # Kill vLLM/Python/Ray processes still holding the port — catches orphaned
  # subprocesses not matched by the pgrep pattern above.  Only kills processes
  # whose command line looks like vLLM-related; warns and skips unrelated ones
  # (e.g. a different service the user runs on the same port).
  local port_pids=""
  if command -v fuser &>/dev/null; then
    port_pids=$(fuser "${PORT}/tcp" 2>/dev/null | tr -s ' ' '\n' | grep -E '^[0-9]+$' || true)
  elif command -v lsof &>/dev/null; then
    port_pids=$(lsof -ti:"${PORT}" 2>/dev/null || true)
  fi
  local killed=0
  for pid in $port_pids; do
    if ps -p "$pid" -o args= 2>/dev/null | grep -qiE 'python|vllm|ray'; then
      local p_children
      p_children=$(pgrep -P "$pid" 2>/dev/null || true)
      kill -9 "$pid" $p_children 2>/dev/null || true
      killed=1
    else
      echo "Warning: port $PORT also used by unrelated process (PID $pid) — not killed."
    fi
  done

  # If no vLLM API server remains on any port, clean up orphaned VLLM::EngineCore / Worker
  # subprocesses so GPU VRAM is fully released before launching the next model.
  if ! pgrep -f "(vllm serve|vllm\.entrypoints\.openai\.api_server)" >/dev/null 2>&1; then
    if pgrep -f "VLLM::(EngineCore|Worker)" >/dev/null 2>&1; then
      pkill -9 -f "VLLM::(EngineCore|Worker)" 2>/dev/null || true
      killed=1
    fi
  fi
  [ "$killed" = "1" ] && sleep 1 || true

  rm -f "$MODEL_FILE"
  echo "Server stopped."
}

# Function to check server health
check_health() {
  local url="http://localhost:$PORT/v1/models"
  curl -s -o /dev/null -w "%{http_code}" "$url" 2>/dev/null
}

# Function to wait for server to be ready
wait_for_server() {
  local elapsed=0
  echo "Waiting for server to be ready..."

  while [ $elapsed -lt $HEALTH_CHECK_TIMEOUT ]; do
    local status
    status=$(check_health)
    if [ "$status" = "200" ]; then
      echo "Server is ready!"
      return 0
    fi

    # Check if process is still running
    if [ -f "$PID_FILE" ]; then
      local pid
      pid=$(cat "$PID_FILE" 2>/dev/null)
      if [ -n "$pid" ] && ! kill -0 "$pid" 2>/dev/null; then
        echo "Error: Server process died unexpectedly."
        echo "Check log file for details: $LOG_FILE"
        echo "--- Full server log ---"
        cat "$LOG_FILE" 2>/dev/null || true
        return 1
      fi
    fi

    printf "."
    sleep $HEALTH_CHECK_INTERVAL
    elapsed=$((elapsed + HEALTH_CHECK_INTERVAL))
  done

  echo ""
  echo "Error: Server failed to start within ${HEALTH_CHECK_TIMEOUT}s timeout."
  echo "Check log file for details: $LOG_FILE"
  echo "--- Full server log ---"
  cat "$LOG_FILE" 2>/dev/null || true
  return 1
}

# Check if same model is already running (unless --restart was requested)
RUNNING_MODEL=$(get_running_model)
if [ "$FORCE_RESTART" = "true" ]; then
  if [ -n "$RUNNING_MODEL" ] || pgrep -f "(vllm serve|vllm\.entrypoints\.openai\.api_server)" >/dev/null 2>&1; then
    echo "Restart requested (--restart). Stopping existing vLLM server..."
    stop_vllm_server
  fi
elif [ "$RUNNING_MODEL" = "$MODEL_NAME" ]; then
  # Verify server is actually responding
  if [ "$(check_health)" = "200" ]; then
    echo "Model '$MODEL_NAME' is already running and healthy."
    echo "Endpoint: http://$HOST:$PORT/v1"
    echo "\$\$ENDPOINT[vLLM API](http://0.0.0.0:${PORT}/v1)"
    echo "\$\$ENDPOINT[Swagger UI](http://0.0.0.0:${PORT}/docs)"
    echo "\$\$FILEPATH[Server Log](${LOG_FILE})"
    echo ""
    echo "To test:"
    echo "  curl http://localhost:$PORT/v1/models"
    exit 0
  else
    echo "Model '$MODEL_NAME' was running but is not responding. Restarting..."
    stop_vllm_server
  fi
elif [ -n "$RUNNING_MODEL" ]; then
  echo "Different model '$RUNNING_MODEL' is currently running."
  stop_vllm_server
elif pgrep -f "(vllm serve|vllm\.entrypoints\.openai\.api_server).*--port $PORT" >/dev/null 2>&1; then
  echo "Found existing vLLM process on port $PORT without PID tracking."
  stop_vllm_server
fi

# Export HuggingFace token for gated model downloads
if [ -n "$HF_TOKEN" ]; then
  export HF_TOKEN
  export HUGGING_FACE_HUB_TOKEN="$HF_TOKEN"
  echo "HuggingFace token configured."
fi

# Start vLLM server
echo "Starting vLLM server with model: $MODEL_NAME"
echo "Log file: $LOG_FILE"

# Clear old log file
> "$LOG_FILE"

# Build vLLM command dynamically using 'vllm serve' when available (with fallback to legacy module).
# Cache full CLI help once (--help=all is required on vLLM 0.30+ where --help prints a compact index).
if command -v vllm >/dev/null 2>&1; then
  VLLM_CMD_ARGS=(
    vllm serve "$MODEL_NAME"
    --host "$HOST"
    --port "$PORT"
    --trust-remote-code
  )
  VLLM_HELP_OUT="$(vllm serve --help=all 2>/dev/null || vllm serve --help 2>/dev/null || true)"
else
  VLLM_CMD_ARGS=(
    python -m vllm.entrypoints.openai.api_server
    --model "$MODEL_NAME"
    --host "$HOST"
    --port "$PORT"
    --trust-remote-code
  )
  VLLM_HELP_OUT="$(python -m vllm.entrypoints.openai.api_server --help 2>/dev/null || true)"
fi

[ -n "$GPU_UTIL" ] && VLLM_CMD_ARGS+=(--gpu-memory-utilization "$GPU_UTIL")
if [ -n "$CTX_LEN" ]; then
  VLLM_CMD_ARGS+=(--max-model-len "$CTX_LEN")
  echo "Context length: $CTX_LEN"
elif echo "$VLLM_HELP_OUT" | grep -qE "'-1' or 'auto'|-1 or 'auto'"; then
  # Automatically uses the model's max context length if it fits in VRAM, or clamps to
  # the largest context length that fits (prevents 128K default KV-cache OOM on 24GB GPUs).
  VLLM_CMD_ARGS+=(--max-model-len auto)
  echo "Context length: auto (fits available GPU VRAM up to model max)"
fi
[ -n "$API_KEY" ]  && VLLM_CMD_ARGS+=(--api-key "$API_KEY")
[ -n "$HF_TOKEN" ] && VLLM_CMD_ARGS+=(--hf-token "$HF_TOKEN")
# Use every GPU on the VM unless --tp narrows it; a benchmark should reflect the whole VM.
if [ -z "$TP_SIZE" ]; then
  if [ "$GPU_TYPE" = "nvidia" ]; then
    TP_SIZE=$(nvidia-smi -L 2>/dev/null | grep -c '^GPU')
  else
    TP_SIZE=$(rocm-smi --showid 2>/dev/null | grep -oE '^GPU\[[0-9]+\]' | sort -u | wc -l)
  fi
fi
if [ "${TP_SIZE:-1}" -gt 1 ] 2>/dev/null; then
  VLLM_CMD_ARGS+=(--tensor-parallel-size "$TP_SIZE")
  echo "Using $TP_SIZE GPUs (tensor parallel)"
fi

# Tool calling. The parser must match the model's own tool-call format, so it is guessed
# from the model name when not given. An unknown family gets no parser rather than a wrong
# one - a mismatched parser yields silently malformed tool calls, which is worse than not
# offering tools at all.
if [ "$ENABLE_TOOLS" = "true" ]; then
  if [ -z "$TOOL_PARSER" ]; then
    case "$(echo "$MODEL_NAME" | tr '[:upper:]' '[:lower:]')" in
      *deepseek-r1-distill*)               TOOL_PARSER="" ;;
      *phi-4-mini*|*phi4-mini*)            TOOL_PARSER="phi4_mini_json" ;;
      *qwen3-coder*|*qwen3_coder*)         TOOL_PARSER="qwen3_coder" ;;
      *qwen*|*hermes*)                     TOOL_PARSER="hermes" ;;
      *llama-3.1*|*llama-3.2*|*llama-3.3*) TOOL_PARSER="llama3_json" ;;
      *llama-4*)                           TOOL_PARSER="llama4_json" ;;
      *mistral*|*mixtral*|*ministral*|*devstral*) TOOL_PARSER="mistral" ;;
      *deepseek-v3*|*deepseek-r1-0528*)    TOOL_PARSER="deepseek_v3" ;;
      *functiongemma*)                     TOOL_PARSER="functiongemma" ;;
      *gemma-4*|*gemma4*)                  TOOL_PARSER="gemma4" ;;
      *granite-4*|*granite4*)              TOOL_PARSER="granite4" ;;
      *granite*)                           TOOL_PARSER="granite" ;;
      *glm-4.7*|*glm47*)                   TOOL_PARSER="glm47" ;;
      *glm-4.5*|*glm45*)                   TOOL_PARSER="glm45" ;;
      *internlm*)                          TOOL_PARSER="internlm" ;;
      *jamba*)                             TOOL_PARSER="jamba" ;;
      *olmo-3*|*olmo3*)                    TOOL_PARSER="olmo3" ;;
      *kimi-k2*)                           TOOL_PARSER="kimi_k2" ;;
      *)                                   TOOL_PARSER="" ;;
    esac
  fi
  if [ -n "$TOOL_PARSER" ] \
    && echo "$VLLM_HELP_OUT" | grep -q -- '--enable-auto-tool-choice' \
    && { [ "$USER_SET_TOOL_PARSER" = "true" ] || echo "$VLLM_HELP_OUT" | grep -qw "$TOOL_PARSER"; }; then
    VLLM_CMD_ARGS+=(--enable-auto-tool-choice --tool-call-parser "$TOOL_PARSER")
    echo "Tool calling enabled (parser: $TOOL_PARSER)"
  else
    echo "Tool calling stays off (no built-in parser matched '$MODEL_NAME', or unsupported by this vLLM version)."
    echo "  Tip: pass --tool-parser NAME to force one, --no-tools to silence this notice, or set Function Calling = Default in Open WebUI."
  fi
fi

if [ "$ENFORCE_EAGER" = "true" ] || { [ "$ENFORCE_EAGER" = "auto" ] && [ "$GPU_TYPE" = "nvidia" ]; }; then
  # vLLM 0.23+ always uses the v1 engine (VLLM_USE_V1=0 is ignored).
  # --enforce-eager skips CUDA graph / Triton compilation for fast startup,
  # but adds host-CPU launch overhead at low concurrency. Pass --no-enforce-eager
  # for steady-state CUDA/HIP graph benchmarking.
  if echo "$VLLM_HELP_OUT" | grep -q -- '--enforce-eager'; then
    VLLM_CMD_ARGS+=(--enforce-eager)
    echo "Execution mode: --enforce-eager (graphs disabled)"
  fi
else
  echo "Execution mode: CUDA/HIP graphs enabled (--no-enforce-eager)"
fi

# Last-resort port cleanup: handles orphaned vLLM/Python/Ray processes when
# stop_vllm_server was never called (no PID file, no MODEL_FILE).
# Only kills processes whose args look vLLM-related; warns and skips others.
for pid in $(fuser "${PORT}/tcp" 2>/dev/null | tr -s ' ' '\n' | grep -E '^[0-9]+$' \
             || lsof -ti:"${PORT}" 2>/dev/null || true); do
  if ps -p "$pid" -o args= 2>/dev/null | grep -qiE 'python|vllm|ray'; then
    p_children=$(pgrep -P "$pid" 2>/dev/null || true)
    kill -9 "$pid" $p_children 2>/dev/null || true
  else
    echo "Warning: port $PORT in use by unrelated process (PID $pid) — not killed."
  fi
done

# Start server in background
nohup "${VLLM_CMD_ARGS[@]}" >> "$LOG_FILE" 2>&1 &

# Save PID and model name
SERVER_PID=$!
echo $SERVER_PID > "$PID_FILE"
echo "$MODEL_NAME" > "$MODEL_FILE"

echo "Server started with PID: $SERVER_PID"

# Wait for server to be ready
if wait_for_server; then
  echo ""
  echo "=========================================="
  echo "vLLM Server Started Successfully!"
  echo "=========================================="
  echo ""
  echo "Model: $MODEL_NAME"
  echo "Endpoint: http://$HOST:$PORT/v1"
  echo "PID: $SERVER_PID"
  echo "Log: $LOG_FILE"
  echo "\$\$ENDPOINT[vLLM API](http://0.0.0.0:${PORT}/v1)"
  echo "\$\$ENDPOINT[Swagger UI](http://0.0.0.0:${PORT}/docs)"
  echo "\$\$FILEPATH[Server Log](${LOG_FILE})"
  echo ""
  echo "Test commands:"
  echo "  curl http://localhost:$PORT/v1/models"
  echo "  curl http://localhost:$PORT/v1/completions -H 'Content-Type: application/json' -d '{\"model\": \"$MODEL_NAME\", \"prompt\": \"Hello\", \"max_tokens\": 50}'"
  echo ""
  exit 0
else
  # Cleanup on failure
  rm -f "$PID_FILE" "$MODEL_FILE"
  exit 1
fi
