savedcmd_modulo_telemetria.mod := printf '%s\n'   modulo_telemetria.o | awk '!x[$$0]++ { print("./"$$0) }' > modulo_telemetria.mod
