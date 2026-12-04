// Entrada do bundle CodeMirror usado pelo OverTex (frontend/vendor/codemirror.js).
export { basicSetup } from 'codemirror';
export { Compartment, EditorState, EditorSelection, Prec, StateField, StateEffect, RangeSetBuilder } from '@codemirror/state';
export { EditorView, keymap, Decoration, ViewPlugin } from '@codemirror/view';
export { HighlightStyle, StreamLanguage, syntaxHighlighting } from '@codemirror/language';
export { stex } from '@codemirror/legacy-modes/mode/stex';
export { tags } from '@lezer/highlight';
export { autocompletion, snippet, snippetCompletion, startCompletion } from '@codemirror/autocomplete';
export { setDiagnostics, lintGutter } from '@codemirror/lint';
export { syntaxTree } from '@codemirror/language';
