//go:build ignore

#include <linux/bpf.h> 
#include <bpf/bpf_helpers.h> //funciones permitidas por linux para obtener PID actual o enviar datos

// Estructura del evento Debe ser idéntica en C y en Go
struct kill_event {
    __u32 sender_pid;
    __u32 target_pid;
    __u32 signal;
};

// Forzamos al compilador a registrar este struct en el archivo final para que Go lo vea
const struct kill_event *unused __attribute__((unused));

// El tubo de comunicación hacia Go Ring Buffer
struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 256 * 1024); // 256 KB de espacio para la cola de eventos
} kill_events SEC(".maps");

// Estructura para leer los argumentos del tracepoint sys_enter_kill
struct syscalls_enter_kill_args {
    unsigned long long unused; // Espacio interno del kernel
    long syscall_nr;           // Numero de llamada (kill)
    long pid;                  // PID objetivo (al que van a matar)
    long sig;                  // Señal (ejempl 9 para SIGKILL)
};

// El Hook/anzuelo Se ejecuta milisegundos antes de que el kernel procese un kill
// en otras palabras le decimos que inyecte esta función justo antes de que se ejecute la llamada del sistema sys_kill
SEC("tracepoint/syscalls/sys_enter_kill")
int trace_kill(struct syscalls_enter_kill_args *ctx) {
    
    // Solo interesa registrar si mandan SIGKILL (9) o SIGTERM (15)
    if (ctx->sig != 9 && ctx->sig != 15) {
        return 0;
    }

    struct kill_event *event;

    // Reservar un espacio en el tubo Ring buffer
    event = bpf_ringbuf_reserve(&kill_events, sizeof(*event), 0);
    if (!event) {
        return 0; // Si no hay espacio aborta
    }

    // Extraer quién disparó el kill
    // bpf_get_current_pid_tgid() devuelve el TGID (PID real) en los 32 bits más altos
    event->sender_pid = bpf_get_current_pid_tgid() >> 32;
    
    // Extraer a quién le dispararon y qué señal enviaron
    event->target_pid = ctx->pid;
    event->signal = ctx->sig;

    // Enviar el evento por el tubo hacia Go
    bpf_ringbuf_submit(event, 0);

    return 0;
}

// Licencia obligatoria para que el Kernel deje correr código eBPF
char __license[] SEC("license") = "Dual MIT/GPL";

