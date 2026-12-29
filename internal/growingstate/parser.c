// A small language for tests of the runtime. Its external scanner keeps a state
// of any length and, like many scanners, does not look at the room it has when
// it writes it.
//
//   b       a token that adds one byte to the state
//   (name)  a token that adds four bytes for each byte of the name
//   -       a token that empties the state
//   .       a token that leaves the state as it is
//   /text   a token up to the end of the line; without one, the scan never ends
//   +       a token whose scan goes on for 1000 steps after the end of the text
//   *       the same with one step more

#include "parser.h"

#include <stdlib.h>
#include <string.h>

#define LANGUAGE_VERSION 14
#define STATE_COUNT 6
#define LARGE_STATE_COUNT 6
#define SYMBOL_COUNT 4
#define TOKEN_COUNT 2
#define EXTERNAL_TOKEN_COUNT 1

enum { sym_token = 1, sym_source = 2, aux_sym_source_repeat1 = 3 };

static const char *const symbol_names[] = {"end", "token", "source", "source_repeat1"};

static const TSSymbol symbol_map[] = {0, sym_token, sym_source, aux_sym_source_repeat1};

static const TSSymbolMetadata symbol_metadata[] = {
  [ts_builtin_sym_end] = {.visible = false, .named = true},
  [sym_token] = {.visible = true, .named = true},
  [sym_source] = {.visible = true, .named = true},
  [aux_sym_source_repeat1] = {.visible = false, .named = false},
};

static const TSSymbol alias_sequences[1][1] = {{0}};
static const uint16_t non_terminal_alias_map[] = {0};
static const TSStateId primary_state_ids[STATE_COUNT] = {0, 1, 2, 3, 4, 5};

static bool lex(TSLexer *lexer, TSStateId state) {
  (void)state;
  if (!lexer->eof(lexer)) return false;
  lexer->result_symbol = ts_builtin_sym_end;
  lexer->mark_end(lexer);
  return true;
}

static const TSLexMode lex_modes[STATE_COUNT] = {
  {.lex_state = 0, .external_lex_state = 1},
  {.lex_state = 0, .external_lex_state = 1},
  {.lex_state = 0, .external_lex_state = 1},
  {.lex_state = 0, .external_lex_state = 1},
  {.lex_state = 0, .external_lex_state = 1},
  {.lex_state = 0},
};

static const bool external_scanner_states[2][EXTERNAL_TOKEN_COUNT] = {{false}, {true}};
static const TSSymbol external_scanner_symbol_map[EXTERNAL_TOKEN_COUNT] = {sym_token};

static const uint16_t parse_table[LARGE_STATE_COUNT][SYMBOL_COUNT] = {
  [0] = {[ts_builtin_sym_end] = ACTIONS(1), [sym_token] = ACTIONS(1)},
  [1] = {
    [sym_source] = STATE(5),
    [aux_sym_source_repeat1] = STATE(2),
    [ts_builtin_sym_end] = ACTIONS(3),
    [sym_token] = ACTIONS(5),
  },
  [2] = {
    [aux_sym_source_repeat1] = STATE(3),
    [ts_builtin_sym_end] = ACTIONS(7),
    [sym_token] = ACTIONS(5),
  },
  [3] = {
    [aux_sym_source_repeat1] = STATE(3),
    [ts_builtin_sym_end] = ACTIONS(9),
    [sym_token] = ACTIONS(11),
  },
  [4] = {[ts_builtin_sym_end] = ACTIONS(14), [sym_token] = ACTIONS(14)},
  [5] = {[ts_builtin_sym_end] = ACTIONS(16)},
};

static const TSParseActionEntry parse_actions[] = {
  [0] = {.entry = {.count = 0, .reusable = false}},
  [1] = {.entry = {.count = 1, .reusable = false}}, RECOVER(),
  [3] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_source, 0, 0, 0),
  [5] = {.entry = {.count = 1, .reusable = true}}, SHIFT(4),
  [7] = {.entry = {.count = 1, .reusable = true}}, REDUCE(sym_source, 1, 0, 0),
  [9] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_source_repeat1, 2, 0, 0),
  [11] = {.entry = {.count = 2, .reusable = true}},
    REDUCE(aux_sym_source_repeat1, 2, 0, 0), SHIFT_REPEAT(4),
  [14] = {.entry = {.count = 1, .reusable = true}}, REDUCE(aux_sym_source_repeat1, 1, 0, 0),
  [16] = {.entry = {.count = 1, .reusable = true}}, ACCEPT_INPUT(),
};

typedef struct {
  char *data;
  size_t length;
  size_t capacity;
} Scanner;

static void scanner_append(Scanner *self, const void *data, size_t length) {
  if (self->length + length > self->capacity) {
    self->capacity = 2 * (self->length + length);
    self->data = realloc(self->data, self->capacity);
    if (!self->data) abort();
  }
  memcpy(self->data + self->length, data, length);
  self->length += length;
}

static void *scanner_create(void) {
  void *self = calloc(1, sizeof(Scanner));
  if (!self) abort();
  return self;
}

static void scanner_destroy(void *payload) {
  free(((Scanner *)payload)->data);
  free(payload);
}

static unsigned scanner_serialize(void *payload, char *buffer) {
  Scanner *self = payload;
  if (self->length > 0) memcpy(buffer, self->data, self->length);
  return (unsigned)self->length;
}

static void scanner_deserialize(void *payload, const char *buffer, unsigned length) {
  Scanner *self = payload;
  self->length = 0;
  if (length > 0) scanner_append(self, buffer, length);
}

static bool scanner_scan(void *payload, TSLexer *lexer, const bool *valid_symbols) {
  Scanner *self = payload;
  if (!valid_symbols[0]) return false;
  while (lexer->lookahead == '\n') lexer->advance(lexer, true);
  switch (lexer->lookahead) {
    case 'b':
      scanner_append(self, "b", 1);
      break;
    case '(':
      lexer->advance(lexer, false);
      while (lexer->lookahead != ')') {
        if (lexer->eof(lexer)) return false;
        scanner_append(self, &lexer->lookahead, sizeof(lexer->lookahead));
        lexer->advance(lexer, false);
      }
      break;
    case '-':
      self->length = 0;
      break;
    case '.':
      break;
    case '/':
      while (lexer->lookahead != '\n') lexer->advance(lexer, false);
      break;
    case '+':
    case '*': {
      int steps = lexer->lookahead == '+' ? 1000 : 1001;
      while (steps-- > 0) lexer->advance(lexer, false);
      break;
    }
    default:
      return false;
  }
  lexer->advance(lexer, false);
  lexer->result_symbol = 0;
  return true;
}

const TSLanguage *tree_sitter_growingstate(void) {
  static const TSLanguage language = {
    .abi_version = LANGUAGE_VERSION,
    .symbol_count = SYMBOL_COUNT,
    .token_count = TOKEN_COUNT,
    .external_token_count = EXTERNAL_TOKEN_COUNT,
    .state_count = STATE_COUNT,
    .large_state_count = LARGE_STATE_COUNT,
    .production_id_count = 1,
    .max_alias_sequence_length = 1,
    .parse_table = &parse_table[0][0],
    .parse_actions = parse_actions,
    .symbol_names = symbol_names,
    .symbol_metadata = symbol_metadata,
    .public_symbol_map = symbol_map,
    .alias_map = non_terminal_alias_map,
    .alias_sequences = &alias_sequences[0][0],
    .lex_modes = (const void *)lex_modes,
    .lex_fn = lex,
    .external_scanner = {
      .states = &external_scanner_states[0][0],
      .symbol_map = external_scanner_symbol_map,
      .create = scanner_create,
      .destroy = scanner_destroy,
      .scan = scanner_scan,
      .serialize = scanner_serialize,
      .deserialize = scanner_deserialize,
    },
    .primary_state_ids = primary_state_ids,
  };
  return &language;
}
