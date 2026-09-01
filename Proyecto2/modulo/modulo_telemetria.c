#include <linux/module.h>
#include <linux/kernel.h>
#include <linux/init.h>
#include <linux/proc_fs.h>
#include <linux/seq_file.h>
#include <linux/sched/signal.h>
#include <linux/sched.h>
#include <linux/mm.h>

#define PROCFS_NAME "continfo_pr2_so1_202307534"

MODULE_LICENSE("GPL");
MODULE_AUTHOR("202307534");
MODULE_DESCRIPTION("Sonda de Kernel para Telemetría de Contenedores");
MODULE_VERSION("1.0");

static int continfo_show(struct seq_file *m, void *v) {
    struct sysinfo i;
    struct task_struct *task;
    unsigned long total_ram, free_ram, used_ram;

    /* Capturar memoria global */
    si_meminfo(&i);
    // convierte las paginas de memoria a Megabytes MB
    // PAGE_SIZE es 4096 bytes 4KB
    total_ram = (i.totalram * i.mem_unit) / (1024 * 1024); /* Convertir a MB*/
    free_ram = (i.freeram * i.mem_unit) / (1024 * 1024);
    used_ram = total_ram - free_ram; /* memoria usada es igual a total menos libre */

    // Escribir al archivo virtual
    seq_printf(m, "=== METRICAS GLOBAL RAM ===\n");
    seq_printf(m, "Total_RAM_MB: %lu\n ", total_ram);
    seq_printf(m, "Free_RAM_MB: %lu\n ", free_ram);
    seq_printf(m, "Used_RAM_MB: %lu\n\n ", used_ram);

    seq_printf(m, "=== PROCESOS ===\n");
    seq_printf(m, " PID , Nombre , VSZ_KB , RSS_KB , Memoria_Perc , CPU_Diff \n");

    /* Iterar sobre todos los procesos activos */
    for_each_process(task) {
        unsigned long vsz = 0; // Tamaño de la memoria virtual
        unsigned long rss = 0; // Memoria física residente
        unsigned long mem_percent = 0; // Porcentaje de memoria usada por el proceso
        unsigned long cpu_time = 0; // Tiempo de CPU usado por el proceso (utime + stime)

        // comprobar que el proceso tenga memoria asociada (ignora hilos del kernel)
        if (task->mm) {
            // VSZ Virtual Memory Size (Tamaño de la memoria virtual)
            vsz = task->mm->total_vm * (PAGE_SIZE / 1024);
            
            // RSS Resident Set Size (Memoria física residente)
            rss = get_mm_rss(task->mm) * (PAGE_SIZE / 1024);
            
            // Porcentaje de Memoria (rss entre totalram)
            if (i.totalram > 0) {
                mem_percent = (get_mm_rss(task->mm) * 100) / i.totalram;
            }
        }

        // Porcentaje de CPU
        // suma el tiempo de ejecución en espacio de usuario (utime) y sistema (stime)
        cpu_time = task->utime + task->stime;

        // Escribimos la información de cada proceso
        // task->comm retorna el nombre/comando básico del proceso
        seq_printf(m, "%d,%s,%lu,%lu,%lu,%lu\n",
                   task->pid,
                   task->comm,
                   vsz,
                   rss,
                   mem_percent,
                   cpu_time);
    }

    return 0;
}

// Función que se llama cuando se abre /proc/continfo...
static int continfo_open(struct inode *inode, struct file *file) {
    return single_open(file, continfo_show, NULL);
}

// Estructura de operaciones para Kernel >= 5.6
static const struct proc_ops continfo_fops = {
    .proc_open = continfo_open,
    .proc_read = seq_read,
    .proc_lseek = seq_lseek,
    .proc_release = single_release,
};

// Función de inicialización al hacer insmod
static int __init modulo_init(void) {
    proc_create(PROCFS_NAME, 0, NULL, &continfo_fops);
    printk(KERN_INFO "Modulo Telemetria: cargado exitosamente en /proc/%s\n", PROCFS_NAME);
    return 0;
}

// Función de limpieza al hacer rmmod
static void __exit modulo_exit(void) {
    remove_proc_entry(PROCFS_NAME, NULL);
    printk(KERN_INFO "Modulo Telemetria: descargado.\n");
}

module_init(modulo_init);
module_exit(modulo_exit);

