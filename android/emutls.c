/* Thread-local storage helper (__emutls_get_address). libgxcore.so imports it from
 * the Discord SDK; the copy in the NDK builtins is hidden, so we provide our own. */
#include <pthread.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
  size_t size;
  size_t align;
  union { uintptr_t index; void *address; } object; /* index starts at 0 */
  void *value;                                      /* initial value, or NULL */
} control;

typedef struct { uintptr_t count; void **slots; } table;

static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_once_t once = PTHREAD_ONCE_INIT;
static pthread_key_t key;
static uintptr_t used;

static void release(void *ptr) {
  table *t = ptr;
  for (uintptr_t i = 0; i < t->count; i++) free(t->slots[i]);
  free(t->slots);
  free(t);
}

static void create_key(void) {
  if (pthread_key_create(&key, release)) abort();
}

__attribute__((visibility("default"))) void *__emutls_get_address(control *c) {
  uintptr_t index = __atomic_load_n(&c->object.index, __ATOMIC_ACQUIRE);
  if (!index) {
    pthread_once(&once, create_key);
    pthread_mutex_lock(&lock);
    index = c->object.index;
    if (!index) {
      index = ++used;
      __atomic_store_n(&c->object.index, index, __ATOMIC_RELEASE);
    }
    pthread_mutex_unlock(&lock);
  }
  pthread_once(&once, create_key);
  table *t = pthread_getspecific(key);
  if (!t) {
    t = calloc(1, sizeof *t);
    if (!t || pthread_setspecific(key, t)) abort();
  }
  if (index > t->count) {
    uintptr_t count = index + 16;
    void **slots = realloc(t->slots, count * sizeof *slots);
    if (!slots) abort();
    memset(slots + t->count, 0, (count - t->count) * sizeof *slots);
    t->slots = slots;
    t->count = count;
  }
  if (!t->slots[index - 1]) {
    size_t align = c->align < sizeof(void *) ? sizeof(void *) : c->align;
    void *p = NULL;
    if (posix_memalign(&p, align, c->size ? c->size : 1)) abort();
    if (c->value) memcpy(p, c->value, c->size);
    else memset(p, 0, c->size);
    t->slots[index - 1] = p;
  }
  return t->slots[index - 1];
}
