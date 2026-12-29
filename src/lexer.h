#ifndef TREE_SITTER_LEXER_H_
#define TREE_SITTER_LEXER_H_

#ifdef __cplusplus
extern "C" {
#endif

#include <setjmp.h>
#include "./length.h"
#include "./subtree.h"
#include "tree_sitter/api.h"
#include "./parser.h"

typedef struct {
  uint32_t value;
  bool valid;
} ColumnData;

// A way out of an external scanner that never returns.
typedef struct {
  jmp_buf target;
  uint32_t advances_at_end;
} ScannerExit;

// None of these saves the signal mask, which would be a system call for each
// scan. On Windows, the jump must not unwind the stack, because that depends on
// unwind data for every frame. No scanner has anything to run on the way.
#if defined(_WIN64) && defined(__x86_64__)
#define scanner_exit_set(target) _setjmp(target, NULL)
#define scanner_exit_take(target) longjmp(target, 1)
#elif defined(_WIN32)
#define scanner_exit_set(target) setjmp(target)
#define scanner_exit_take(target) longjmp(target, 1)
#else
#define scanner_exit_set(target) _setjmp(target)
#define scanner_exit_take(target) _longjmp(target, 1)
#endif

typedef struct {
  TSLexer data;
  Length current_position;
  Length token_start_position;
  Length token_end_position;

  TSRange *included_ranges;
  const char *chunk;
  TSInput input;
  TSLogger logger;

  uint32_t included_range_count;
  uint32_t current_included_range_index;
  uint32_t chunk_start;
  uint32_t chunk_size;
  uint32_t lookahead_size;
  bool did_get_column;
  ColumnData column_data;
  ScannerExit *scanner_exit; // set while an external scanner runs

  char debug_buffer[TREE_SITTER_SERIALIZATION_BUFFER_SIZE];
} Lexer;

void ts_lexer_init(Lexer *self);
void ts_lexer_delete(Lexer *self);
void ts_lexer_set_input(Lexer *self, TSInput input);
void ts_lexer_reset(Lexer *self, Length position);
void ts_lexer_start(Lexer *self);
void ts_lexer_finish(Lexer *self, uint32_t *lookahead_end_byte);
void ts_lexer_mark_end(Lexer *self);
bool ts_lexer_set_included_ranges(Lexer *self, const TSRange *ranges, uint32_t count);
TSRange *ts_lexer_included_ranges(const Lexer *self, uint32_t *count);

#ifdef __cplusplus
}
#endif

#endif  // TREE_SITTER_LEXER_H_
