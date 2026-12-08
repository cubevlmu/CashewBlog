<script setup lang="ts">
// Block-based WYSIWYG Markdown editor with Vuetify 3 shell controls. Markdown stays the
// canonical value: each block keeps its source, edited blocks are re-serialized from the
// DOM, and syntax the editor cannot represent is kept as raw source blocks.
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import BlockInspector from "./BlockInspector.vue";
import EditableSurface from "./EditableSurface.vue";
import EditorCodeBlock from "./EditorCodeBlock.vue";
import EditorLinkDialog from "./EditorLinkDialog.vue";
import EditorTable from "./EditorTable.vue";
import EditorToolbar from "./EditorToolbar.vue";
import MediaPickerDialog from "./MediaPickerDialog.vue";
import SlashMenu from "./SlashMenu.vue";
import "./editor.css";
import {
  BLOCK_TYPES,
  EditHistory,
  INSERT_ITEMS,
  blockType,
  convertBlock,
  enterRule,
  filterInsertItems,
  insertItemBlock,
  shortcutRule,
  type BlockType,
  type LinkValue,
  type MarkCommand,
} from "../editor/editor-commands";
import {
  applyInlineShortcut,
  caretAtEnd,
  caretAtStart,
  caretOffset,
  caretOnEdgeLine,
  checkboxHtml,
  closestInSelection,
  extractAfterCaret,
  insertHtmlAtCaret,
  listHtml,
  placeRange,
  quoteHtml,
  readInline,
  readList,
  readListSurface,
  readQuote,
  selectionRange,
  setCaret,
  splitAtCaret,
  textLength,
  toggleInlineCode,
} from "../editor/dom";
import { escapeText, inlineHtml, serializeInline } from "../editor/inline-markdown";
import {
  emptyList,
  parseHeading,
  parseImage,
  parseList,
  parseQuote,
  serializeHeading,
  serializeImage,
  serializeList,
  serializeQuote,
  type ImageModel,
} from "../editor/markdown-blocks";
import { createBlock, parseMarkdown, rawLabel, serializeMarkdown, type MarkdownBlock } from "../editor/markdown-document";
import { errorMessage, upload } from "../state";
import type { MediaAssetDto } from "../api/types";
import {
  EDITOR_ITEM_ICONS,
  mdiArrowDown,
  mdiArrowUp,
  mdiCheck,
  mdiChevronRight,
  mdiCodeTags,
  mdiContentCopy,
  mdiContentCut,
  mdiContentPaste,
  mdiDotsVertical,
  mdiFileDocumentEditOutline,
  mdiFormatBold,
  mdiFormatItalic,
  mdiFormatStrikethrough,
  mdiImageOutline,
  mdiLinkVariant,
  mdiPencilOutline,
  mdiPlusCircleOutline,
  mdiRefresh,
  mdiSwapHorizontal,
  mdiTrashCanOutline,
  resolveMdiIcon,
} from "../shared/icons";

const props = defineProps<{ modelValue: string }>();
const emit = defineEmits<{
  "update:modelValue": [value: string];
  error: [message: string];
}>();

type Surface = InstanceType<typeof EditableSurface>;
type Focusable = { focus: (position?: "start" | "end") => void };

const root = ref<HTMLElement>();
const fileInput = ref<HTMLInputElement>();
const blocks = ref<MarkdownBlock[]>([]);
const activeId = ref<string | null>(null);
const canUndo = ref(false);
const canRedo = ref(false);
const uploading = ref(0);
const failedUploads = ref<File[]>([]);
const dragging = ref(false);
const compact = ref(false);
const refs = new Map<string, Surface | Focusable | HTMLElement>();
const history = new EditHistory(props.modelValue);
let lastEmitted = props.modelValue;
let composing = false;
let remembered: { id: string; range: Range | null } | null = null;

const activeIndex = computed(() => blocks.value.findIndex((block) => block.id === activeId.value));
const activeBlock = computed(() => blocks.value[activeIndex.value]);

// Document state -------------------------------------------------------------------------------

function withTrailingParagraph(list: MarkdownBlock[]) {
  if (list.at(-1)?.kind !== "paragraph") list.push(createBlock("paragraph"));
  return list;
}
function load(markdown: string) {
  const parsed = parseMarkdown(markdown);
  blocks.value = withTrailingParagraph(parsed.document.blocks);
  if (parsed.failed) emit("error", "正文 Markdown 无法完整解析，已按原文保留。");
}
load(props.modelValue);

function emitChange(coalesce = false) {
  const value = serializeMarkdown({ blocks: blocks.value });
  if (value === lastEmitted) return;
  lastEmitted = value;
  history.record(value, coalesce);
  canUndo.value = history.canUndo;
  canRedo.value = history.canRedo;
  emit("update:modelValue", value);
}
function indexOf(id: string | null | undefined) {
  return blocks.value.findIndex((block) => block.id === id);
}
function splice(index: number, remove: number, ...insert: MarkdownBlock[]) {
  blocks.value.splice(index, remove, ...insert);
  withTrailingParagraph(blocks.value);
  emitChange();
}
function setSource(block: MarkdownBlock, source: string) {
  block.source = source;
  emitChange(true);
}
function applyHistory(value: string | null) {
  if (value === null) return;
  const index = Math.max(0, activeIndex.value);
  lastEmitted = value;
  load(value);
  canUndo.value = history.canUndo;
  canRedo.value = history.canRedo;
  emit("update:modelValue", value);
  const block = blocks.value[Math.min(index, blocks.value.length - 1)];
  if (block) void focusBlock(block.id);
}

watch(
  () => props.modelValue,
  (value) => {
    if (value === lastEmitted || composing) return;
    lastEmitted = value;
    history.record(value);
    canUndo.value = history.canUndo;
    canRedo.value = history.canRedo;
    load(value);
  },
);

// Block refs and focus ------------------------------------------------------------------------

function setRef(id: string, value: unknown) {
  if (value) refs.set(id, value as Surface | Focusable | HTMLElement);
  else refs.delete(id);
}
function surfaceOf(id: string): Surface | null {
  const target = refs.get(id);
  return target && !(target instanceof HTMLElement) && "sync" in target ? target : null;
}
function elementOf(id: string): HTMLElement | null {
  const target = refs.get(id);
  if (target instanceof HTMLElement) return target;
  return surfaceOf(id)?.element ?? null;
}
async function focusBlock(id: string, position: "start" | "end" | number = "end") {
  await nextTick();
  activeId.value = id;
  const target = refs.get(id);
  if (!target) return;
  if (target instanceof HTMLElement) target.focus();
  else if ("sync" in target) {
    const host = target.element;
    if (!host) return;
    const items = host.querySelectorAll<HTMLElement>("li");
    const element = items.length ? items[position === "start" ? 0 : items.length - 1] : host;
    setCaret(element, position === "start" ? 0 : position);
  } else target.focus(position === "start" ? "start" : "end");
}
function moveFocus(id: string, direction: -1 | 1) {
  const block = blocks.value[indexOf(id) + direction];
  if (!block) return false;
  void focusBlock(block.id, direction < 0 ? "end" : "start");
  return true;
}
function onFocusIn(event: FocusEvent) {
  const host = (event.target as HTMLElement).closest<HTMLElement>("[data-block-id]");
  if (host?.dataset.blockId) activeId.value = host.dataset.blockId;
}
function currentSurface(): HTMLElement | null {
  const selection = window.getSelection();
  const node = selection?.rangeCount ? selection.getRangeAt(0).startContainer : null;
  const element = node instanceof HTMLElement ? node : node?.parentElement;
  const surface = element?.closest<HTMLElement>(".md-surface");
  return surface && root.value?.contains(surface) ? surface : null;
}
function notifyInput(element: HTMLElement) {
  element.dispatchEvent(new Event("input", { bubbles: true }));
}
function contentLength(element: HTMLElement) {
  return textLength(element) - (element.lastChild instanceof HTMLBRElement ? 1 : 0);
}

// Renderers and readers per block kind ---------------------------------------------------------

const renderQuote = (source: string) => quoteHtml(parseQuote(source) ?? [""]);
const readQuoteSurface = (element: HTMLElement) => serializeQuote(readQuote(element));
const renderList = (source: string) => listHtml(parseList(source) ?? emptyList(false, false));
function headingLevel(block: MarkdownBlock) {
  return parseHeading(block.source)?.level ?? 1;
}
function renderHeading(source: string) {
  return inlineHtml(parseHeading(source)?.text ?? "");
}
function headingReader(block: MarkdownBlock) {
  return (element: HTMLElement) => serializeHeading({ level: headingLevel(block), text: readInline(element, false) });
}
function listReader(block: MarkdownBlock) {
  return (element: HTMLElement) =>
    serializeList(readListSurface(element, parseList(block.source) ?? emptyList(false, false)));
}
function imageOf(block: MarkdownBlock): ImageModel {
  return parseImage(block.source) ?? { alt: "", url: "", title: "" };
}
function rawPreview(source: string) {
  const lines = source.split("\n");
  return lines.length > 8 ? `${lines.slice(0, 8).join("\n")}\n…` : source;
}

// Typing: shortcuts and slash menu --------------------------------------------------------------

function plainText(element: HTMLElement) {
  return (element.textContent ?? "").replace(/\u00a0/g, " ").replace(/[\u200b\ufeff]/g, "");
}
function stripLeadingText(element: HTMLElement, length: number) {
  const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
  let remaining = length;
  while (remaining > 0 && walker.nextNode()) {
    const node = walker.currentNode as Text;
    const take = Math.min(remaining, node.data.length);
    node.data = node.data.slice(take);
    remaining -= take;
  }
}
function onSurfaceChange(block: MarkdownBlock, source: string) {
  setSource(block, source);
  const element = elementOf(block.id);
  if (!element) return;
  if (block.kind === "paragraph") {
    const text = plainText(element);
    if (/^\/\S{0,24}$/.test(text) && caretAtEnd(element)) openSlash(block, text.slice(1));
    else if (slash.open) closeSlash();
    const rule = shortcutRule(text);
    if (rule && caretOffset(element) === rule.length) {
      stripLeadingText(element, rule.length);
      let next = convertBlock(createBlock("paragraph", readInline(element)), rule.type);
      const list = rule.start && rule.start !== 1 ? parseList(next.source) : null;
      if (list) next = createBlock("list", serializeList({ ...list, start: rule.start! }));
      splice(indexOf(block.id), 1, next);
      void focusBlock(next.id, "start");
      return;
    }
  }
  if (applyInlineShortcut(element)) notifyInput(element);
}

const slash = reactive({ open: false, blockId: "", query: "", highlighted: 0, top: 0, left: 0 });
const slashItems = computed(() => filterInsertItems(slash.query));
function openSlash(block: MarkdownBlock, query: string) {
  const element = elementOf(block.id);
  if (!element || !root.value) return;
  const box = root.value.getBoundingClientRect();
  const rect = element.getBoundingClientRect();
  if (compact.value) {
    insertMenu.targetId = block.id;
    insertMenu.drawer = true;
    return;
  }
  if (slash.blockId !== block.id || slash.query !== query) slash.highlighted = 0;
  Object.assign(slash, { open: true, blockId: block.id, query, top: rect.bottom - box.top + 4, left: rect.left - box.left });
}
function closeSlash() {
  slash.open = false;
}
function onSlashKey(event: KeyboardEvent) {
  const count = slashItems.value.length;
  if (event.key === "ArrowDown" || event.key === "ArrowUp") {
    event.preventDefault();
    if (count) slash.highlighted = (slash.highlighted + (event.key === "ArrowDown" ? 1 : count - 1)) % count;
    return true;
  }
  if (event.key === "Enter" || event.key === "Tab") {
    const item = slashItems.value[slash.highlighted];
    if (!item) return false;
    event.preventDefault();
    chooseInsert(item.key);
    return true;
  }
  if (event.key === "Escape") {
    event.preventDefault();
    closeSlash();
    return true;
  }
  return false;
}

// Keyboard ---------------------------------------------------------------------------------------

const isMod = (event: KeyboardEvent) => event.ctrlKey || event.metaKey;

function onRootKeydown(event: KeyboardEvent) {
  if (!isMod(event) || event.altKey) return;
  const key = event.key.toLowerCase();
  if (key === "z" || key === "y") {
    event.preventDefault();
    applyHistory(key === "y" || event.shiftKey ? history.redo() : history.undo());
  }
}
function onBeforeInput(event: Event) {
  const type = (event as InputEvent).inputType;
  if (type === "historyUndo" || type === "historyRedo") {
    event.preventDefault();
    applyHistory(type === "historyUndo" ? history.undo() : history.redo());
  }
}
function onComposition(active: boolean) {
  composing = active;
}
function onFormatShortcut(event: KeyboardEvent) {
  if (!isMod(event) || event.altKey) return false;
  const key = event.key.toLowerCase();
  if (key === "b") toggleMark("bold");
  else if (key === "i") toggleMark("italic");
  else if (key === "e") toggleMark("code");
  else if (key === "x" && event.shiftKey) toggleMark("strike");
  else if (key === "k") openLink();
  else return false;
  event.preventDefault();
  return true;
}
function navigate(event: KeyboardEvent, block: MarkdownBlock, element: HTMLElement) {
  if (event.shiftKey || isMod(event) || event.altKey) return;
  const back =
    (event.key === "ArrowUp" && caretOnEdgeLine(element, "first")) || (event.key === "ArrowLeft" && caretAtStart(element));
  const forward =
    (event.key === "ArrowDown" && caretOnEdgeLine(element, "last")) || (event.key === "ArrowRight" && caretAtEnd(element));
  if ((back && moveFocus(block.id, -1)) || (forward && moveFocus(block.id, 1))) event.preventDefault();
}

function onTextKeydown(event: KeyboardEvent, block: MarkdownBlock) {
  if (event.isComposing || event.keyCode === 229) return;
  const element = event.currentTarget as HTMLElement;
  if (slash.open && slash.blockId === block.id && onSlashKey(event)) return;
  if (onFormatShortcut(event)) return;
  const index = indexOf(block.id);

  if (event.key === "Enter" && !event.shiftKey && !isMod(event)) {
    if (block.kind === "blockquote") return quoteEnter(event, block, element);
    event.preventDefault();
    const rule = block.kind === "paragraph" ? enterRule(plainText(element).trim()) : null;
    if (rule) {
      const trailing = rule.kind === "thematic-break" ? [createBlock("paragraph")] : [];
      splice(index, 1, rule, ...trailing);
      if (rule.kind === "raw") openRaw(rule.id);
      else void focusBlock((trailing[0] ?? rule).id, "start");
      return;
    }
    if (block.kind === "heading" && caretAtStart(element) && plainText(element)) {
      splice(index, 0, createBlock("paragraph"));
      return;
    }
    const halves = splitAtCaret(element);
    if (!halves) return;
    block.source = block.kind === "heading" ? serializeHeading({ level: headingLevel(block), text: halves.before }) : halves.before;
    const next = createBlock("paragraph", halves.after);
    splice(index + 1, 0, next);
    void focusBlock(next.id, "start");
    return;
  }
  if (event.key === "Enter" && block.kind === "heading") {
    event.preventDefault();
    return;
  }
  if (event.key === "Backspace" && !isMod(event) && caretAtStart(element)) {
    if (block.kind === "heading" || block.kind === "blockquote") {
      event.preventDefault();
      const next = convertBlock(block, "paragraph");
      splice(index, 1, next);
      void focusBlock(next.id, "start");
      return;
    }
    const previous = blocks.value[index - 1];
    if (!previous) return;
    event.preventDefault();
    const previousElement = elementOf(previous.id);
    if ((previous.kind === "paragraph" || previous.kind === "heading") && previousElement) {
      const offset = contentLength(previousElement);
      previous.source =
        previous.kind === "heading"
          ? serializeHeading({ level: headingLevel(previous), text: (parseHeading(previous.source)?.text ?? "") + block.source })
          : previous.source + block.source;
      splice(index, 1);
      void focusBlock(previous.id, offset);
    } else if (!block.source.trim()) {
      splice(index, 1);
      void focusBlock(previous.id);
    } else void focusBlock(previous.id);
    return;
  }
  if (event.key === "Delete" && block.kind === "paragraph" && caretAtEnd(element)) {
    const next = blocks.value[index + 1];
    if (next?.kind !== "paragraph") return;
    event.preventDefault();
    const offset = contentLength(element);
    block.source += next.source;
    splice(index + 1, 1);
    void focusBlock(block.id, offset);
    return;
  }
  navigate(event, block, element);
}

function quoteEnter(event: KeyboardEvent, block: MarkdownBlock, element: HTMLElement) {
  const paragraph = closestInSelection(element, "p, div");
  if (!paragraph || paragraph === element || paragraph !== element.lastElementChild || plainText(paragraph).trim()) return;
  event.preventDefault();
  paragraph.remove();
  const index = indexOf(block.id);
  const next = createBlock("paragraph");
  if (!plainText(element).trim()) splice(index, 1, next);
  else {
    block.source = serializeQuote(readQuote(element));
    splice(index + 1, 0, next);
  }
  void focusBlock(next.id, "start");
}

// Lists ------------------------------------------------------------------------------------------

function nestedList(item: HTMLElement) {
  return item.querySelector<HTMLElement>(":scope > ul, :scope > ol");
}
function childList(parent: HTMLElement, like: HTMLElement) {
  let list = nestedList(parent);
  if (!list) {
    list = document.createElement(like.tagName.toLowerCase());
    list.dataset.mdMarker = like.dataset.mdMarker ?? (like.tagName === "OL" ? "." : "-");
    parent.appendChild(list);
  }
  return list;
}
function indentItem(item: HTMLElement) {
  const previous = item.previousElementSibling;
  if (!(previous instanceof HTMLElement) || previous.tagName !== "LI") return false;
  childList(previous, item.parentElement!).appendChild(item);
  return true;
}
function outdentItem(item: HTMLElement) {
  const list = item.parentElement!;
  const parentItem = list.parentElement;
  if (!parentItem || parentItem.tagName !== "LI") return false;
  const following: Element[] = [];
  for (let sibling = item.nextElementSibling; sibling; sibling = sibling.nextElementSibling) following.push(sibling);
  if (following.length) {
    const target = childList(item, list);
    following.forEach((node) => target.appendChild(node));
  }
  parentItem.after(item);
  if (!list.children.length) list.remove();
  return true;
}
function listFallback(block: MarkdownBlock) {
  return parseList(block.source) ?? emptyList(false, false);
}
function exitList(block: MarkdownBlock, element: HTMLElement, item: HTMLElement) {
  const list = item.parentElement!;
  const position = Array.from(list.children).indexOf(item);
  const rest = document.createElement(list.tagName.toLowerCase());
  rest.dataset.mdMarker = list.dataset.mdMarker ?? "";
  if (list instanceof HTMLOListElement) (rest as HTMLOListElement).start = (list.start || 1) + position;
  while (item.nextElementSibling) rest.appendChild(item.nextElementSibling);
  item.remove();
  const index = indexOf(block.id);
  const paragraph = createBlock("paragraph");
  const after = rest.children.length ? [createBlock("list", serializeList(readList(rest)))] : [];
  if (!list.children.length) splice(index, 1, paragraph, ...after);
  else {
    block.source = serializeList(readListSurface(element, listFallback(block)));
    splice(index + 1, 0, paragraph, ...after);
  }
  void focusBlock(paragraph.id, "start");
}
function liftFirstItem(block: MarkdownBlock, element: HTMLElement, item: HTMLElement) {
  const paragraph = createBlock("paragraph", readInline(item));
  item.remove();
  const index = indexOf(block.id);
  if (!element.querySelector("li")) splice(index, 1, paragraph);
  else {
    block.source = serializeList(readListSurface(element, listFallback(block)));
    splice(index, 0, paragraph);
  }
  void focusBlock(paragraph.id, "start");
}
function onListKeydown(event: KeyboardEvent, block: MarkdownBlock) {
  if (event.isComposing || event.keyCode === 229) return;
  if (onFormatShortcut(event)) return;
  const element = event.currentTarget as HTMLElement;
  const item = closestInSelection(element, "li");
  if (!item) return navigate(event, block, element);
  const topList = element.querySelector(":scope > ul, :scope > ol");
  const nested = nestedList(item);

  if (event.key === "Tab") {
    event.preventDefault();
    const offset = caretOffset(item);
    if (event.shiftKey ? outdentItem(item) : indentItem(item)) {
      setCaret(item, Math.max(0, offset));
      notifyInput(element);
    }
    return;
  }
  if (event.key === "Enter" && !event.shiftKey && !isMod(event)) {
    event.preventDefault();
    if (!nested && !readInline(item).trim()) {
      if (item.parentElement !== topList) {
        outdentItem(item);
        setCaret(item, 0);
        notifyInput(element);
      } else exitList(block, element, item);
      return;
    }
    const tail = extractAfterCaret(item, nested);
    const next = document.createElement("li");
    if (item.classList.contains("md-task")) {
      next.className = "md-task";
      next.innerHTML = checkboxHtml(false);
    }
    if (tail) next.appendChild(tail);
    if (!plainText(next).trim() && !next.querySelector("[data-md], img")) next.appendChild(document.createElement("br"));
    if (nested) next.appendChild(nested);
    if (!plainText(item).trim() && !item.querySelector("[data-md], img")) item.appendChild(document.createElement("br"));
    item.after(next);
    setCaret(next, 0);
    notifyInput(element);
    return;
  }
  if (event.key === "Backspace" && !isMod(event) && caretAtStart(item)) {
    const checkbox = item.querySelector(":scope > input[type=checkbox]");
    if (checkbox) {
      event.preventDefault();
      checkbox.remove();
      item.classList.remove("md-task");
      notifyInput(element);
    } else if (item.parentElement !== topList) {
      event.preventDefault();
      outdentItem(item);
      setCaret(item, 0);
      notifyInput(element);
    } else if (!item.previousElementSibling && !nested) {
      event.preventDefault();
      liftFirstItem(block, element, item);
    }
    return;
  }
  navigate(event, block, element);
}

// Non-text blocks (image, rule, raw) --------------------------------------------------------------

function onObjectKeydown(event: KeyboardEvent, block: MarkdownBlock) {
  if (event.target !== event.currentTarget) return;
  const index = indexOf(block.id);
  if (event.key === "Enter") {
    event.preventDefault();
    if (block.kind === "raw") return openRaw(block.id);
    const next = createBlock("paragraph");
    splice(index + 1, 0, next);
    void focusBlock(next.id, "start");
  } else if (event.key === "Backspace" || event.key === "Delete") {
    event.preventDefault();
    removeBlock(block.id);
  } else if (event.key === "ArrowUp" || event.key === "ArrowLeft") {
    if (moveFocus(block.id, -1)) event.preventDefault();
  } else if (event.key === "ArrowDown" || event.key === "ArrowRight") {
    if (moveFocus(block.id, 1)) event.preventDefault();
  }
}
function exitBlock(block: MarkdownBlock) {
  const index = indexOf(block.id);
  const after = blocks.value[index + 1];
  if (after?.kind === "paragraph" && !after.source.trim()) return void focusBlock(after.id, "start");
  const next = createBlock("paragraph");
  splice(index + 1, 0, next);
  void focusBlock(next.id, "start");
}

// Block commands -----------------------------------------------------------------------------------

function convertActive(type: BlockType) {
  const block = activeBlock.value;
  if (!block || blockType(block) === type) return;
  const next = convertBlock(block, type);
  splice(activeIndex.value, 1, next);
  void focusBlock(next.id);
}
function removeBlock(id: string) {
  const index = indexOf(id);
  if (index < 0) return;
  splice(index, 1);
  const neighbour = blocks.value[Math.max(0, index - 1)];
  if (neighbour) void focusBlock(neighbour.id);
}
function moveBlock(id: string, delta: -1 | 1) {
  const index = indexOf(id);
  const target = index + delta;
  if (index < 0 || target < 0 || target >= blocks.value.length) return;
  const [block] = blocks.value.splice(index, 1);
  splice(target, 0, block);
}
function duplicateBlock(id: string) {
  const index = indexOf(id);
  const block = blocks.value[index];
  if (!block) return;
  const copy = createBlock(block.kind, block.source);
  splice(index + 1, 0, copy);
  void focusBlock(copy.id);
}
function toggleMark(command: MarkCommand) {
  const element = currentSurface();
  if (!element) return;
  if (command === "code") {
    toggleInlineCode(element);
    notifyInput(element);
  } else document.execCommand(command === "bold" ? "bold" : command === "italic" ? "italic" : "strikeThrough");
}

// Insert menu ---------------------------------------------------------------------------------------

const insertMenu = reactive({
  targetId: "" as string,
  drawer: false,
  popover: false,
  targetEl: undefined as HTMLElement | undefined,
});
function openInsertMenu(event?: Event, targetId = activeId.value ?? blocks.value.at(-1)?.id ?? "") {
  closeSlash();
  insertMenu.targetId = targetId;
  const anchor = (event?.currentTarget as HTMLElement | undefined) ?? undefined;
  if (compact.value || !anchor) insertMenu.drawer = true;
  else {
    insertMenu.targetEl = anchor;
    insertMenu.popover = true;
  }
}
function chooseInsert(key: string) {
  const fromSlash = slash.open;
  const targetId = fromSlash ? slash.blockId : insertMenu.targetId || activeId.value;
  closeSlash();
  insertMenu.popover = false;
  insertMenu.drawer = false;
  let index = indexOf(targetId);
  if (index < 0) index = blocks.value.length - 1;
  const target = blocks.value[index];
  const replace = target.kind === "paragraph" && (!plainText(elementOf(target.id) ?? document.createElement("p")).trim() || fromSlash);
  if (replace) target.source = "";
  if (key === "image" || key === "file" || key === "media") {
    activeId.value = target.id;
    remembered = { id: target.id, range: null };
    if (key === "media") libraryVisible.value = true;
    else pickFiles(key);
    return;
  }
  if (key === "raw") {
    const block = createBlock("raw");
    splice(replace ? index : index + 1, replace ? 1 : 0, block);
    openRaw(block.id);
    return;
  }
  const block = insertItemBlock(key);
  if (!block) return;
  splice(replace ? index : index + 1, replace ? 1 : 0, block);
  if (block.kind === "raw") openRaw(block.id);
  else void focusBlock(block.id);
}

// Block actions ---------------------------------------------------------------------------------------

const actions = reactive({
  id: "",
  drawer: false,
  popover: false,
  targetEl: undefined as HTMLElement | undefined,
});
const actionsBlock = computed(() => blocks.value.find((block) => block.id === actions.id));
function openActions(id: string | null | undefined, event?: Event, anchor?: HTMLElement) {
  if (!id) return;
  actions.id = id;
  activeId.value = id;
  const el = anchor ?? (event?.currentTarget as HTMLElement | undefined);
  if (compact.value || !el) actions.drawer = true;
  else {
    actions.targetEl = el;
    actions.popover = true;
  }
}
function closeActions() {
  actions.drawer = false;
  actions.popover = false;
}
function onAction(run: () => void) {
  closeActions();
  run();
}
function applyImage(model: ImageModel) {
  const block = actionsBlock.value;
  if (!block) return;
  closeActions();
  block.source = serializeImage(model);
  emitChange();
}

// Context menu ----------------------------------------------------------------------------------------

type ContextMenuItem = {
  label?: string;
  icon?: string;
  disabled?: boolean;
  separator?: boolean;
  command?: () => void;
  items?: ContextMenuItem[];
};

const context = reactive({
  open: false,
  x: 0,
  y: 0,
  id: "",
  text: false,
  hasSelection: false,
});
let contextSelection: { element: HTMLElement; range: Range } | null = null;
let lastContextOpen = 0;
let press: { timer: number; x: number; y: number } | null = null;

function openContext(id: string, event?: MouseEvent) {
  const now = Date.now();
  if (now - lastContextOpen < 800) return;
  lastContextOpen = now;
  const element = currentSurface();
  const range = element ? selectionRange(element) : null;
  contextSelection = element && range ? { element, range: range.cloneRange() } : null;
  Object.assign(context, { id, text: !!element, hasSelection: !!range && !range.collapsed });
  activeId.value = id;
  closeSlash();
  if (compact.value || !event) openActions(id);
  else {
    context.x = event.clientX;
    context.y = event.clientY;
    context.open = true;
  }
}
function onContextMenu(event: MouseEvent) {
  if (event.shiftKey) return;
  const host = (event.target as HTMLElement).closest<HTMLElement>("[data-block-id]");
  if (!host?.dataset.blockId || !root.value?.contains(host)) return;
  event.preventDefault();
  cancelPress();
  openContext(host.dataset.blockId, event);
}
function cancelPress() {
  if (press) window.clearTimeout(press.timer);
  press = null;
}
function onTouchStart(event: TouchEvent) {
  cancelPress();
  const touch = event.touches[0];
  const id = (event.target as HTMLElement).closest<HTMLElement>("[data-block-id]")?.dataset.blockId;
  if (event.touches.length !== 1 || !touch || !id) return;
  const timer = window.setTimeout(() => {
    press = null;
    openContext(id);
  }, 550);
  press = { timer, x: touch.clientX, y: touch.clientY };
}
function onTouchMove(event: TouchEvent) {
  const touch = event.touches[0];
  if (press && touch && Math.hypot(touch.clientX - press.x, touch.clientY - press.y) > 10) cancelPress();
}
function withContextSelection(run: () => void) {
  const saved = contextSelection;
  if (!saved?.element.isConnected) return;
  saved.element.focus({ preventScroll: true });
  placeRange(saved.range);
  run();
}
async function pasteFromClipboard() {
  const saved = contextSelection;
  try {
    const text = await navigator.clipboard.readText();
    if (!saved?.element.isConnected) return;
    saved.element.focus({ preventScroll: true });
    placeRange(saved.range);
    pasteText(saved.element, text);
  } catch {
    emit("error", "浏览器未允许读取剪贴板，请使用 Ctrl+V 粘贴。");
  }
}
function runContextCommand(item: ContextMenuItem) {
  context.open = false;
  item.command?.();
}
const contextItems = computed<ContextMenuItem[]>(() => {
  const index = indexOf(context.id);
  const block = blocks.value[index];
  if (!block) return [];
  const type = blockType(block);
  const mark = (label: string, command: MarkCommand): ContextMenuItem => ({
    label,
    disabled: !context.hasSelection,
    command: () => withContextSelection(() => toggleMark(command)),
  });
  return [
    ...(context.text
      ? [
          { label: "剪切", icon: mdiContentCut, disabled: !context.hasSelection, command: () => withContextSelection(() => document.execCommand("cut")) },
          { label: "复制", icon: mdiContentCopy, disabled: !context.hasSelection, command: () => withContextSelection(() => document.execCommand("copy")) },
          { label: "粘贴", icon: mdiContentPaste, command: () => void pasteFromClipboard() },
          { separator: true },
          {
            label: "格式",
            icon: mdiPencilOutline,
            items: [
              mark("加粗", "bold"),
              mark("斜体", "italic"),
              mark("删除线", "strike"),
              mark("行内代码", "code"),
              { label: "链接…", icon: mdiLinkVariant, command: () => withContextSelection(openLink) },
            ],
          },
        ]
      : []),
    ...(type
      ? [
          {
            label: "转换为",
            icon: mdiSwapHorizontal,
            items: BLOCK_TYPES.map((item) => ({
              label: item.label,
              icon: EDITOR_ITEM_ICONS[item.value] ?? resolveMdiIcon(item.icon),
              disabled: item.value === type,
              command: () => convertActive(item.value),
            })),
          },
        ]
      : []),
    {
      label: "在下方插入",
      icon: mdiPlusCircleOutline,
      items: INSERT_ITEMS.map((item) => ({
        label: item.label,
        icon: EDITOR_ITEM_ICONS[item.key] ?? resolveMdiIcon(item.icon),
        command: () => {
          insertMenu.targetId = block.id;
          chooseInsert(item.key);
        },
      })),
    },
    { separator: true },
    ...(block.kind === "raw" ? [{ label: "编辑源码…", icon: mdiFileDocumentEditOutline, command: () => openRaw(block.id) }] : []),
    ...(block.kind === "image"
      ? [{ label: "图片属性…", icon: mdiImageOutline, command: () => openActions(block.id, undefined, elementOf(block.id) ?? undefined) }]
      : []),
    { label: "上移", icon: mdiArrowUp, disabled: index === 0, command: () => moveBlock(block.id, -1) },
    { label: "下移", icon: mdiArrowDown, disabled: index >= blocks.value.length - 1, command: () => moveBlock(block.id, 1) },
    { label: "复制此块", icon: mdiContentCopy, command: () => duplicateBlock(block.id) },
    { label: "删除此块", icon: mdiTrashCanOutline, command: () => removeBlock(block.id) },
  ];
});

// Raw source dialog --------------------------------------------------------------------------------------

const raw = reactive({ visible: false, id: "", value: "" });
function openRaw(id: string) {
  const block = blocks.value.find((item) => item.id === id);
  if (!block) return;
  Object.assign(raw, { id, value: block.source, visible: true });
}
function saveRaw() {
  const index = indexOf(raw.id);
  raw.visible = false;
  if (index < 0) return;
  const parsed = parseMarkdown(raw.value).document.blocks;
  splice(index, 1, ...parsed);
  const last = parsed.at(-1) ?? blocks.value[Math.min(index, blocks.value.length - 1)];
  if (last) void focusBlock(last.id);
}
function onRawHide() {
  const index = indexOf(raw.id);
  if (index >= 0 && blocks.value[index].kind === "raw" && !blocks.value[index].source.trim()) splice(index, 1);
}

// Links ---------------------------------------------------------------------------------------------------

const link = reactive({ visible: false, editing: false, value: { text: "", href: "", title: "" } as LinkValue });
let linkContext: { element: HTMLElement; range: Range | null; anchor: HTMLAnchorElement | null } | null = null;
function openLink() {
  const element = currentSurface();
  const range = element ? (selectionRange(element)?.cloneRange() ?? null) : null;
  const anchor = element ? (closestInSelection(element, "a") as HTMLAnchorElement | null) : null;
  linkContext = element ? { element, range, anchor } : null;
  link.editing = !!anchor;
  link.value = {
    text: anchor?.textContent ?? range?.toString() ?? "",
    href: anchor?.getAttribute("href") ?? "",
    title: anchor?.getAttribute("title") ?? "",
  };
  link.visible = true;
}
function applyLink(value: LinkValue) {
  const context = linkContext;
  const text = value.text || value.href;
  if (!context) {
    insert(serializeInline([{ type: "text", text, marks: [], link: { href: value.href, title: value.title } }]));
    return;
  }
  const { element, anchor } = context;
  if (anchor) {
    anchor.setAttribute("href", value.href);
    if (value.title) anchor.setAttribute("title", value.title);
    else anchor.removeAttribute("title");
    if (anchor.textContent !== text) anchor.textContent = text;
    notifyInput(element);
    return;
  }
  element.focus({ preventScroll: true });
  if (context.range) placeRange(context.range);
  else setCaret(element);
  const range = selectionRange(element);
  if (!range) return;
  const created = document.createElement("a");
  created.setAttribute("href", value.href);
  if (value.title) created.setAttribute("title", value.title);
  if (!range.collapsed && (!value.text || value.text === range.toString())) created.appendChild(range.extractContents());
  else {
    range.deleteContents();
    created.textContent = text;
  }
  range.insertNode(created);
  range.setStartAfter(created);
  range.collapse(true);
  placeRange(range);
  notifyInput(element);
}
function removeLink() {
  const anchor = linkContext?.anchor;
  if (!anchor || !linkContext) return;
  anchor.replaceWith(...Array.from(anchor.childNodes));
  notifyInput(linkContext.element);
}
function onLinkClose() {
  linkContext?.element.focus({ preventScroll: true });
}

// Selection bubble -------------------------------------------------------------------------------------------

const bubble = reactive({ visible: false, top: 0, left: 0 });
let hoverCapable = false;
function onSelectionChange() {
  const selection = window.getSelection();
  const surface = currentSurface();
  if (!hoverCapable || compact.value || !surface || !selection || selection.isCollapsed || !root.value) {
    bubble.visible = false;
    return;
  }
  const rect = selection.getRangeAt(0).getBoundingClientRect();
  const box = root.value.getBoundingClientRect();
  const width = 180;
  bubble.top = Math.max(48, rect.top - box.top - 48);
  bubble.left = Math.max(8, Math.min(rect.left - box.left + rect.width / 2 - width / 2, box.width - width - 8));
  bubble.visible = true;
}

// Media: uploads, paste and drop --------------------------------------------------------------------------------

const pickKind = ref<"image" | "file" | "replace">("image");
function pickFiles(kind: "image" | "file" | "replace") {
  if (kind !== "replace" && !remembered) rememberSelection();
  pickKind.value = kind;
  if (!fileInput.value) return;
  fileInput.value.value = "";
  fileInput.value.accept = kind === "file" ? "" : "image/*";
  fileInput.value.multiple = kind !== "replace";
  fileInput.value.click();
}
function onFilesPicked() {
  const files = Array.from(fileInput.value?.files ?? []);
  if (pickKind.value === "replace") void addFiles(files.slice(0, 1), actions.id);
  else void addFiles(files);
}
async function addFiles(files: File[], replaceId?: string) {
  if (!files.length) return;
  if (uploading.value) {
    emit("error", "已有文件正在上传，请稍候。");
    return;
  }
  if (!replaceId && !remembered) rememberSelection();
  uploading.value = files.length;
  for (const file of files) {
    try {
      const asset = await upload(file);
      const name = (asset.altText ?? asset.originalFileName).replace(/[\[\]\\]/g, "");
      const target = replaceId ? blocks.value.find((block) => block.id === replaceId) : undefined;
      if (target) {
        const model = parseImage(target.source);
        target.source = serializeImage({ alt: model?.alt || name, url: asset.url, title: model?.title ?? "" });
        emitChange();
      } else {
        insert(asset.kind === "image" ? `![${name}](${asset.url})` : `[${name}](${asset.url})`);
        rememberSelection();
      }
    } catch (error) {
      failedUploads.value.push(file);
      emit("error", errorMessage(error));
    } finally {
      uploading.value--;
    }
  }
  remembered = null;
}
function retryUploads() {
  const files = failedUploads.value;
  failedUploads.value = [];
  void addFiles(files);
}
function onPaste(event: ClipboardEvent) {
  const files = Array.from(event.clipboardData?.files ?? []);
  if (files.length) {
    event.preventDefault();
    rememberSelection();
    void addFiles(files);
    return;
  }
  const element = currentSurface();
  if (!element) return;
  event.preventDefault();
  pasteText(element, event.clipboardData?.getData("text/plain") ?? "");
}
function pasteText(element: HTMLElement, raw: string) {
  const text = raw.replace(/\r\n?/g, "\n");
  if (!text) return;
  const host = element.closest<HTMLElement>("[data-block-id]");
  const block = blocks.value.find((item) => item.id === host?.dataset.blockId);
  if (block?.kind === "paragraph" && element === elementOf(block.id)) {
    rememberSelection();
    insert(text);
    return;
  }
  const parsed = parseMarkdown(text).document.blocks;
  const inline =
    parsed.length === 1 && parsed[0].kind === "paragraph"
      ? parsed[0].source
      : text.split(/\n+/).map((line) => escapeText(line.trim())).join(" ");
  insertHtmlAtCaret(element, inlineHtml(inline));
  notifyInput(element);
}
function caretRangeAt(x: number, y: number): Range | null {
  const doc = document as Document & {
    caretRangeFromPoint?: (x: number, y: number) => Range | null;
    caretPositionFromPoint?: (x: number, y: number) => { offsetNode: Node; offset: number } | null;
  };
  if (doc.caretRangeFromPoint) return doc.caretRangeFromPoint(x, y);
  const position = doc.caretPositionFromPoint?.(x, y);
  if (!position) return null;
  const range = document.createRange();
  range.setStart(position.offsetNode, position.offset);
  return range;
}
function onDragOver(event: DragEvent) {
  if (!event.dataTransfer?.types.includes("Files")) return;
  event.preventDefault();
  dragging.value = true;
}
function onDrop(event: DragEvent) {
  dragging.value = false;
  const files = Array.from(event.dataTransfer?.files ?? []);
  if (!files.length) return;
  event.preventDefault();
  const range = caretRangeAt(event.clientX, event.clientY);
  const node = range?.startContainer;
  const host = (node instanceof HTMLElement ? node : node?.parentElement)?.closest<HTMLElement>("[data-block-id]");
  if (range && host?.dataset.blockId && root.value?.contains(host)) {
    activeId.value = host.dataset.blockId;
    placeRange(range);
  }
  rememberSelection();
  void addFiles(files);
}

// Selection memory and insertion -------------------------------------------------------------------------

function rememberSelection() {
  const id = activeId.value ?? blocks.value.at(-1)?.id;
  if (!id) return;
  const element = elementOf(id);
  const range = element ? selectionRange(element) : null;
  remembered = { id, range: range?.cloneRange() ?? null };
}
function insert(markdown: string) {
  const target = remembered ?? { id: activeId.value ?? blocks.value.at(-1)!.id, range: null };
  remembered = null;
  const parsed = parseMarkdown(markdown).document.blocks;
  if (!parsed.length) return;
  let index = indexOf(target.id);
  if (index < 0) index = blocks.value.length - 1;
  const block = blocks.value[index];
  const surface = surfaceOf(block.id);
  const element = surface?.element;
  const restore = () => {
    if (!element) return;
    element.focus({ preventScroll: true });
    if (target.range && element.contains(target.range.startContainer)) placeRange(target.range);
    else setCaret(element);
  };
  if (element && parsed.length === 1 && parsed[0].kind === "paragraph") {
    restore();
    insertHtmlAtCaret(element, inlineHtml(parsed[0].source));
    notifyInput(element);
    activeId.value = block.id;
    return;
  }
  if (block.kind === "paragraph" && element) {
    restore();
    const halves = splitAtCaret(element) ?? { before: block.source, after: "" };
    splice(
      index,
      1,
      ...(halves.before.trim() ? [createBlock("paragraph", halves.before)] : []),
      ...parsed,
      ...(halves.after.trim() ? [createBlock("paragraph", halves.after)] : []),
    );
  } else splice(index + 1, 0, ...parsed);
  void focusBlock(parsed.at(-1)!.id);
}

// Media library ------------------------------------------------------------------------------------------

const libraryVisible = ref(false);
function openLibrary() {
  if (!remembered) rememberSelection();
  libraryVisible.value = true;
}
function onLibrarySelect(asset: MediaAssetDto) {
  libraryVisible.value = false;
  const name = (asset.altText ?? asset.originalFileName).replace(/[\[\]\\]/g, "");
  insert(asset.kind === "image" ? `![${name}](${asset.url})` : `[${name}](${asset.url})`);
}
function onLibraryHide() {
  remembered = null;
}

// Lifecycle ----------------------------------------------------------------------------------------------

let media: MediaQueryList | null = null;
function onMedia() {
  compact.value = !!media?.matches;
}
onMounted(() => {
  media = window.matchMedia("(max-width: 639px)");
  media.addEventListener("change", onMedia);
  onMedia();
  hoverCapable = window.matchMedia("(hover: hover) and (pointer: fine)").matches;
  document.addEventListener("selectionchange", onSelectionChange);
});
onBeforeUnmount(() => {
  media?.removeEventListener("change", onMedia);
  document.removeEventListener("selectionchange", onSelectionChange);
  refs.clear();
});
</script>

<template>
  <v-card rounded="lg" style="overflow: visible">
  <section
    ref="root"
    class="md-editor d-flex flex-column position-relative"
    style="min-width: 0"
    :class="{ 'is-dragging': dragging }"
    @focusin="onFocusIn"
    @keydown="onRootKeydown"
    @beforeinput="onBeforeInput"
    @compositionstart="onComposition(true)"
    @compositionend="onComposition(false)"
    @paste="onPaste"
    @dragover="onDragOver"
    @dragleave="dragging = false"
    @drop="onDrop"
  >
    <EditorToolbar
      :type="blockType(activeBlock)"
      :can-undo="canUndo"
      :can-redo="canRedo"
      :uploading="uploading > 0"
      :compact="compact"
      @undo="applyHistory(history.undo())"
      @redo="applyHistory(history.redo())"
      @type="convertActive"
      @mark="toggleMark"
      @link="openLink"
      @insert="openInsertMenu($event)"
      @actions="openActions(activeId ?? blocks.at(-1)?.id, undefined, $event)"
      @upload="pickFiles"
      @library="openLibrary"
    />

    <div v-if="uploading || failedUploads.length" class="d-flex flex-column ga-2 px-4 pt-3 px-sm-8" aria-live="polite">
      <v-alert v-if="uploading" type="info" variant="tonal" density="compact">
        正在上传 {{ uploading }} 个文件，可继续编辑…
      </v-alert>
      <v-alert v-if="failedUploads.length" type="error" variant="tonal" density="compact">
        <div class="d-flex flex-wrap align-center ga-2">
          <span>{{ failedUploads.length }} 个文件上传失败，内容未改动。</span>
          <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" @click="retryUploads">重试</v-btn>
          <v-btn size="small" variant="text" color="secondary" @click="failedUploads = []">忽略</v-btn>
        </div>
      </v-alert>
    </div>

    <div
      class="md-content md-content-area d-flex flex-column flex-grow-1"
      @contextmenu="onContextMenu"
      @touchstart.passive="onTouchStart"
      @touchmove.passive="onTouchMove"
      @touchend="cancelPress"
      @touchcancel="cancelPress"
    >
      <div
        v-for="block in blocks"
        :key="block.id"
        :data-block-id="block.id"
        class="md-block position-relative"
        :class="{ 'is-active': block.id === activeId }"
      >
        <v-btn
          :icon="mdiDotsVertical"
          variant="text"
          size="x-small"
          color="secondary"
          class="md-handle"
          aria-label="块操作"
          title="块操作"
          @mousedown.prevent
          @click="openActions(block.id, $event)"
        />

        <EditableSurface
          v-if="block.kind === 'paragraph'"
          :ref="(value) => setRef(block.id, value)"
          tag="p"
          :source="block.source"
          :render="inlineHtml"
          :read="readInline"
          label="正文段落"
          :placeholder="blocks.length === 1 || block.id === activeId ? '输入正文，或输入 / 插入内容' : ''"
          :class="{ 'is-empty': !block.source }"
          @change="onSurfaceChange(block, $event)"
          @keydown="onTextKeydown($event, block)"
        />
        <EditableSurface
          v-else-if="block.kind === 'heading'"
          :ref="(value) => setRef(block.id, value)"
          :tag="`h${headingLevel(block)}`"
          :source="block.source"
          :render="renderHeading"
          :read="headingReader(block)"
          :label="`标题 ${headingLevel(block)}`"
          :placeholder="`标题 ${headingLevel(block)}`"
          :class="{ 'is-empty': !parseHeading(block.source)?.text }"
          @change="onSurfaceChange(block, $event)"
          @keydown="onTextKeydown($event, block)"
        />
        <EditableSurface
          v-else-if="block.kind === 'blockquote'"
          :ref="(value) => setRef(block.id, value)"
          tag="blockquote"
          :source="block.source"
          :render="renderQuote"
          :read="readQuoteSurface"
          label="引用"
          @change="onSurfaceChange(block, $event)"
          @keydown="onTextKeydown($event, block)"
        />
        <EditableSurface
          v-else-if="block.kind === 'list'"
          :ref="(value) => setRef(block.id, value)"
          class="md-list"
          :source="block.source"
          :render="renderList"
          :read="listReader(block)"
          label="列表"
          @change="onSurfaceChange(block, $event)"
          @keydown="onListKeydown($event, block)"
        />
        <EditorCodeBlock
          v-else-if="block.kind === 'code'"
          :ref="(value) => setRef(block.id, value)"
          :source="block.source"
          @change="setSource(block, $event)"
          @exit="exitBlock(block)"
          @remove="removeBlock(block.id)"
          @navigate="moveFocus(block.id, $event === 'up' ? -1 : 1)"
        />
        <EditorTable
          v-else-if="block.kind === 'table'"
          :ref="(value) => setRef(block.id, value)"
          :source="block.source"
          @change="setSource(block, $event)"
          @exit="exitBlock(block)"
          @remove="removeBlock(block.id)"
          @navigate="moveFocus(block.id, $event === 'up' ? -1 : 1)"
        />
        <figure
          v-else-if="block.kind === 'image'"
          :ref="(value) => setRef(block.id, value)"
          tabindex="0"
          class="md-image"
          :aria-label="`图片：${imageOf(block).alt || imageOf(block).url}`"
          @keydown="onObjectKeydown($event, block)"
          @dblclick="openActions(block.id)"
        >
          <img :src="imageOf(block).url" :alt="imageOf(block).alt" loading="lazy" />
          <figcaption>{{ imageOf(block).alt || "（无替代文本）" }}</figcaption>
        </figure>
        <div
          v-else-if="block.kind === 'thematic-break'"
          :ref="(value) => setRef(block.id, value)"
          tabindex="0"
          role="separator"
          aria-label="分割线"
          class="md-rule"
          @keydown="onObjectKeydown($event, block)"
        >
          <hr />
        </div>
        <v-sheet
          v-else
          :ref="(value: unknown) => setRef(block.id, value)"
          tabindex="0"
          border
          rounded="lg"
          color="surface-light"
          class="md-raw pa-3 my-1"
          style="border-style: dashed !important"
          :aria-label="`${rawLabel(block.source)}，按 Enter 编辑源码`"
          @keydown="onObjectKeydown($event, block)"
          @dblclick="openRaw(block.id)"
        >
          <div class="d-flex align-center justify-space-between ga-2">
            <span class="d-inline-flex align-center ga-1 text-caption font-weight-medium cb-muted">
              <v-icon :icon="mdiFileDocumentEditOutline" size="14" />
              {{ rawLabel(block.source) }}
            </span>
            <v-btn variant="text" size="small" :prepend-icon="mdiPencilOutline" @click="openRaw(block.id)">
              编辑源码
            </v-btn>
          </div>
          <pre>{{ rawPreview(block.source) }}</pre>
        </v-sheet>
      </div>
      <div
        class="flex-grow-1"
        style="min-height: 6rem; cursor: text"
        aria-hidden="true"
        @click="focusBlock(blocks.at(-1)!.id)"
      />
    </div>

    <v-card
      v-if="slash.open && slashItems.length"
      elevation="6"
      border
      rounded="lg"
      width="256"
      class="position-absolute"
      style="z-index: 30; overflow: hidden"
      :style="{ top: `${slash.top}px`, left: `${slash.left}px` }"
    >
      <SlashMenu :items="slashItems" :highlighted="slash.highlighted" @select="chooseInsert" />
    </v-card>

    <v-sheet
      v-if="bubble.visible"
      elevation="6"
      border
      rounded="lg"
      color="surface"
      class="position-absolute d-inline-flex align-center ga-0 pa-1"
      style="z-index: 30; width: max-content; overflow: hidden; white-space: nowrap"
      :style="{ top: `${bubble.top}px`, left: `${bubble.left}px` }"
      role="toolbar"
      aria-label="文本格式"
    >
      <v-btn :icon="mdiFormatBold" variant="text" size="small" density="compact" color="secondary" aria-label="加粗" title="加粗 (Ctrl+B)" @mousedown.prevent @click="toggleMark('bold')" />
      <v-btn :icon="mdiFormatItalic" variant="text" size="small" density="compact" color="secondary" aria-label="斜体" title="斜体 (Ctrl+I)" @mousedown.prevent @click="toggleMark('italic')" />
      <v-btn :icon="mdiFormatStrikethrough" variant="text" size="small" density="compact" color="secondary" aria-label="删除线" title="删除线 (Ctrl+Shift+X)" @mousedown.prevent @click="toggleMark('strike')" />
      <v-btn :icon="mdiCodeTags" variant="text" size="small" density="compact" color="secondary" aria-label="行内代码" title="行内代码 (Ctrl+E)" @mousedown.prevent @click="toggleMark('code')" />
      <v-btn :icon="mdiLinkVariant" variant="text" size="small" density="compact" color="secondary" aria-label="链接" title="链接 (Ctrl+K)" @mousedown.prevent @click="openLink" />
    </v-sheet>

    <input ref="fileInput" type="file" style="display: none" @change="onFilesPicked" />
    <MediaPickerDialog v-model:visible="libraryVisible" header="从媒体库插入" @select="onLibrarySelect" @hide="onLibraryHide" />
  </section>
  </v-card>

  <!-- Context Menu -->
  <v-menu v-model="context.open" :target="[context.x, context.y]" :close-on-content-click="false">
    <v-list density="compact" min-width="200">
      <template v-for="(item, i) in contextItems" :key="i">
        <v-divider v-if="item.separator" />
        <v-list-item
          v-else-if="item.items"
          :prepend-icon="item.icon"
          :title="item.label"
        >
          <template #append>
            <v-icon :icon="mdiChevronRight" size="16" />
          </template>
          <v-menu activator="parent" submenu open-on-hover open-on-click location="end">
            <v-list density="compact" min-width="170">
              <v-list-item
                v-for="(sub, j) in item.items"
                :key="j"
                :prepend-icon="sub.icon"
                :title="sub.label"
                :disabled="sub.disabled"
                @click="runContextCommand(sub)"
              />
            </v-list>
          </v-menu>
        </v-list-item>
        <v-list-item
          v-else
          :prepend-icon="item.icon"
          :title="item.label"
          :disabled="item.disabled"
          @click="runContextCommand(item)"
        />
      </template>
    </v-list>
  </v-menu>

  <!-- Insert Menu (Desktop Popover + Mobile Bottom Sheet) -->
  <v-menu v-model="insertMenu.popover" :target="insertMenu.targetEl" location="bottom start">
    <v-card width="260" elevation="4">
      <SlashMenu :items="INSERT_ITEMS" @select="chooseInsert" />
    </v-card>
  </v-menu>
  <v-bottom-sheet v-model="insertMenu.drawer">
    <v-card>
      <v-card-title class="text-subtitle-1 pt-4 px-4">插入内容</v-card-title>
      <v-card-text class="pa-2">
        <SlashMenu :items="INSERT_ITEMS" @select="chooseInsert" />
      </v-card-text>
    </v-card>
  </v-bottom-sheet>

  <!-- Block Actions (Desktop Popover + Mobile Bottom Sheet) -->
  <v-menu
    v-model="actions.popover"
    :target="actions.targetEl"
    :close-on-content-click="false"
    location="bottom start"
  >
    <v-card elevation="4" class="pa-2">
      <BlockInspector
        v-if="actionsBlock"
        :block="actionsBlock"
        :index="indexOf(actionsBlock.id)"
        :count="blocks.length"
        :uploading="uploading > 0"
        @convert="onAction(() => convertActive($event))"
        @move="(delta) => onAction(() => moveBlock(actions.id, delta))"
        @duplicate="onAction(() => duplicateBlock(actions.id))"
        @remove="onAction(() => removeBlock(actions.id))"
        @insert="onAction(() => openInsertMenu(undefined, actions.id))"
        @source="onAction(() => openRaw(actions.id))"
        @image="applyImage"
        @replace="pickFiles('replace')"
      />
    </v-card>
  </v-menu>
  <v-bottom-sheet v-model="actions.drawer">
    <v-card>
      <v-card-title class="text-subtitle-1 pt-4 px-4">块操作</v-card-title>
      <v-card-text class="pa-3">
        <BlockInspector
          v-if="actionsBlock"
          :block="actionsBlock"
          :index="indexOf(actionsBlock.id)"
          :count="blocks.length"
          :uploading="uploading > 0"
          @convert="onAction(() => convertActive($event))"
          @move="(delta) => onAction(() => moveBlock(actions.id, delta))"
          @duplicate="onAction(() => duplicateBlock(actions.id))"
          @remove="onAction(() => removeBlock(actions.id))"
          @insert="onAction(() => openInsertMenu(undefined, actions.id))"
          @source="onAction(() => openRaw(actions.id))"
          @image="applyImage"
          @replace="pickFiles('replace')"
        />
      </v-card-text>
    </v-card>
  </v-bottom-sheet>

  <!-- Raw Source Dialog -->
  <v-dialog
    :model-value="raw.visible"
    max-width="768"
    @update:model-value="!$event && (raw.visible = false, onRawHide())"
  >
    <v-card>
      <v-card-title class="text-h6 pt-5 px-6">编辑 Markdown 源码</v-card-title>
      <v-card-text class="px-6 py-3">
        <p class="mt-0 mb-3 text-body-2 cb-muted">
          站点扩展语法（提示框、折叠、数学公式、视频、文件树等）在这里按原文编辑，保存时只替换这一块。
        </p>
        <v-textarea
          v-model="raw.value"
          auto-grow
          rows="10"
          spellcheck="false"
          aria-label="Markdown 源码"
          class="cb-mono text-body-2"
        />
      </v-card-text>
      <v-card-actions class="px-6 pb-5 pt-2">
        <v-spacer />
        <v-btn variant="text" color="secondary" @click="raw.visible = false; onRawHide()">取消</v-btn>
        <v-btn color="primary" :prepend-icon="mdiCheck" @click="saveRaw">应用</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <EditorLinkDialog
    v-model:visible="link.visible"
    :value="link.value"
    :editing="link.editing"
    @submit="applyLink"
    @remove="removeLink"
    @close="onLinkClose"
  />
</template>
