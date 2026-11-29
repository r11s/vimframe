" vimframe: Verbindung zwischen Vim und der Oberfläche.
" Wird von vimframe beim Start geladen, die vimrc bleibt unverändert.

if exists('g:loaded_vimframe') || !has('channel') || empty($VIMFRAME_ADDR)
  finish
endif
let g:loaded_vimframe = 1

let s:cpo_save = &cpo
set cpo&vim

" Im Menü gewähltes Farbschema, von vimframe gemerkt ("": keines).
let s:choice = $VIMFRAME_COLORS
let s:choice_background = $VIMFRAME_BACKGROUND

" Welche Schemas hell oder dunkel aussehen (siehe themes.vim).
" Sprache von vimframe, für die eigenen Meldungen.
let s:german = $VIMFRAME_LANG ==# 'de'
let s:themes_script = $VIMFRAME_THEMES
let s:themes = {}

" Markdown-Vorschau: ihr Fenster bekommt den Text der md, die Vim zeigt.
let s:preview = 0
let s:preview_file = []    " zuletzt gesehene Datei
let s:preview_visit = 0    " zählt Wechsel zu einer md
let s:previewed = []       " Stand des zuletzt geschickten Texts
let s:preview_content = {}
let s:preview_timer = 0
" Während des Ordnerwechsels geht nichts an die Vorschau.
let s:switching = 0

" Der letzte Stand von vimframe: Ordner, Dateien, Cursor (JSON), "" ohne.
let s:restore = $VIMFRAME_RESTORE
" Solange er nicht hergestellt ist, meldet Vim beim Beenden nichts: sonst
" ginge der gemerkte Stand verloren.
let s:restoring = s:restore !=# ''
let s:cursor = {}    " Cursor je Buffer, gemerkt beim Verlassen
let s:jump = {}      " dorthin beim ersten Anzeigen

function! s:Connect(addr, token) abort
  let s:channel = ch_open(a:addr, {'mode': 'json', 'waittime': 2000})
  if ch_status(s:channel) !=# 'open'
    echohl WarningMsg
    echomsg 'vimframe: ' . (s:german ? 'keine Verbindung' : 'no connection')
    echohl None
    return
  endif
  call ch_sendexpr(s:channel, {'event': 'hello', 'token': a:token})

  augroup vimframe
    autocmd!
    " Erst nach der vimrc und den Plugins; ++nested für deren ColorScheme.
    autocmd VimEnter * ++nested call s:StartColors()
    autocmd BufWinEnter * call s:Jump(str2nr(expand('<abuf>')))
    autocmd BufLeave * let s:cursor[expand('<abuf>')] = [line('.'), col('.')]
    autocmd VimLeavePre * call s:ReportSession()
    autocmd VimEnter,BufEnter,BufFilePost,BufWritePost * call s:ReportFile()
    " Immer wenn Vim auf Eingaben wartet: so entgeht Tabs und Statusleiste
    " keine Änderung, auch nicht an 'modified' (dafür hat Vim kein Ereignis).
    autocmd SafeState,SafeStateAgain * call s:ReportState()
    autocmd BufLeave * call s:FlushPreview()
  augroup END
endfunction

" Von vimframe nach der Begrüssung aufgerufen. Nicht schon bei VimEnter:
" Die Begrüssung überschriebe sonst eine Rückfrage zur Swap-Datei.
function! VimframeRestore() abort
  if s:restoring
    call s:FromNormalMode("\<Plug>(vimframe-restore)")
  endif
endfunction

" Öffnet Ordner und Dateien vom letzten Mal. Zurück kommt der Befehl, der die
" aktive Datei zeigt. Die Zuordnung führt ihn selbst aus: Liegt eine
" Swap-Datei da, fragt Vim so wie beim Öffnen von Hand.
function! s:Restore() abort
  if !s:restoring
    return ''
  endif
  let last = json_decode(s:restore)
  if last.folder !=# '' && isdirectory(last.folder)
    execute 'cd' fnameescape(last.folder)
  endif

  " Der leere Buffer, mit dem Vim ohne Datei beginnt.
  let s:unused = bufname('%') ==# '' && &buftype ==# '' && !&modified
        \ && line('$') == 1 && getline(1) ==# '' ? bufnr('%') : 0
  " Zuerst alle in die Liste, in der Reihenfolge der Tabs.
  let first = 0
  let active = 0
  for file in last.files
    if !filereadable(file.path)
      continue
    endif
    let nr = bufadd(file.path)
    call setbufvar(nr, '&buflisted', 1)
    let s:jump[nr] = [file.line, file.column]
    let s:cursor[nr] = s:jump[nr]
    let first = first ? first : nr
    if file.path ==# last.active
      let active = nr
    endif
  endfor

  if !first
    let s:restoring = 0
    return ''
  endif
  " Weiter, sobald Vim wieder auf Eingaben wartet, auch nach einer Rückfrage.
  autocmd vimframe SafeState * ++once call s:Restored()
  return 'buffer ' . (active ? active : first)
endfunction

function! s:Restored() abort
  if s:unused && bufexists(s:unused) && s:unused != bufnr('%')
    execute 'bwipeout' s:unused
  endif
  let s:restoring = 0
endfunction

function! s:Jump(nr) abort
  if has_key(s:jump, a:nr) && a:nr == bufnr('%')
    let [lnum, column] = remove(s:jump, a:nr)
    call cursor(min([lnum, line('$')]), column)
    normal! zv
  endif
endfunction

" Vim beendet sich: offene Dateien und Cursor für das nächste Mal.
function! s:ReportSession() abort
  if s:restoring || ch_status(s:channel) !=# 'open'
    return
  endif
  let files = []
  for file in s:FileBuffers()
    if file.name ==# ''
      continue
    endif
    let window = file.bufnr == bufnr('%') ? win_getid()
          \ : get(win_findbuf(file.bufnr), 0, 0)
    let [lnum, column] = window ? getcurpos(window)[1:2]
          \ : get(s:cursor, file.bufnr, [file.lnum, 1])
    call add(files, {'path': file.name, 'line': lnum, 'column': column})
  endfor
  " Zeigt das aktive Fenster z. B. die Hilfe, gilt die Datei daneben.
  let active = ''
  for nr in [bufnr('%')] + tabpagebuflist()
    if buflisted(nr) && s:IsFile(nr) && bufname(nr) !=# ''
      let active = getbufinfo(nr)[0].name
      break
    endif
  endfor
  call ch_sendexpr(s:channel, {'event': 'session', 'files': files, 'active': active})
endfunction

" Meldet die aktive Datei an vimframe.
function! s:ReportFile() abort
  if ch_status(s:channel) ==# 'open'
    call ch_sendexpr(s:channel, {'event': 'file', 'name': expand('%:p')})
  endif
endfunction

" Offene Dateien, ohne Hilfe-, Terminal-, Quickfix- und ähnliche Buffer.
function! s:FileBuffers() abort
  return filter(getbufinfo({'buflisted': 1}),
        \ {_, b -> index(['', 'acwrite'], getbufvar(b.bufnr, '&buftype')) >= 0})
endfunction

" Meldet offene Dateien und Cursor, aber nur was sich geändert hat.
let s:reported = {}
function! s:ReportState() abort
  if ch_status(s:channel) !=# 'open'
    return
  endif
  call s:Report(s:Buffers())
  call s:Report(s:Status())
  call s:WatchPreview()
endfunction

" Die Vorschau ein- oder ausschalten, aufgerufen von vimframe.
function! VimframePreview(on) abort
  let s:preview = a:on
  let s:preview_file = []
  let s:previewed = []
  let s:preview_content = {}
  if s:preview
    call s:SendPreview(0)
  endif
endfunction

" Den Text noch einmal schicken, z. B. an das eben geöffnete Vorschaufenster.
function! VimframePreviewResend() abort
  if !s:preview
    return
  endif
  if s:IsMarkdown(bufnr('%'))
    call s:SendPreview(0)
  elseif !empty(s:preview_content)
    call ch_sendexpr(s:channel, s:preview_content)
  endif
endfunction

function! s:IsFile(nr) abort
  return index(['', 'acwrite'], getbufvar(a:nr, '&buftype')) >= 0
endfunction

function! s:IsMarkdown(nr) abort
  return s:IsFile(a:nr) && (getbufvar(a:nr, '&filetype') ==# 'markdown'
        \ || bufname(a:nr) =~? '\.\(md\|markdown\|mdown\|mkd\|mkdn\)$')
endfunction

" Zählt, wenn Vim zu einer anderen Datei gewechselt hat und diese eine md ist.
" Hilfe, Terminal usw. zählen nicht: von dort zurück ist kein Wechsel.
function! s:Visit() abort
  let here = bufnr('%')
  if !s:IsFile(here)
    return
  endif
  let file = [here, bufname(here), s:IsMarkdown(here)]
  if file !=# s:preview_file
    let s:preview_file = file
    let s:preview_visit += file[2]
  endif
endfunction

function! s:PreviewKey() abort
  return [s:preview_visit, bufnr('%'), b:changedtick, &filetype, bufname('%')]
endfunction

" Hat sich der Text geändert, bald schicken. Beim Tippen höchstens alle
" 150 Millisekunden.
function! s:WatchPreview() abort
  if !s:preview || s:switching
    return
  endif
  call s:Visit()
  if !s:preview_timer && s:IsMarkdown(bufnr('%')) && s:previewed !=# s:PreviewKey()
    let s:preview_timer = timer_start(150, function('s:SendPreview'))
  endif
endfunction

" Vor einem Dateiwechsel das zuletzt Getippte noch mitschicken.
function! s:FlushPreview() abort
  if s:preview && !s:switching && s:IsMarkdown(bufnr('%')) && s:previewed !=# s:PreviewKey()
    call timer_stop(s:preview_timer)
    call s:SendPreview(0)
  endif
endfunction

function! s:SendPreview(timer) abort
  let s:preview_timer = 0
  if !s:preview || s:switching || ch_status(s:channel) !=# 'open'
    return
  endif
  call s:Visit()
  let nr = bufnr('%')
  if !s:IsMarkdown(nr)
    return
  endif
  let s:previewed = s:PreviewKey()
  let message = {'event': 'preview', 'buffer': nr, 'visit': s:preview_visit,
        \ 'path': bufname(nr) ==# '' ? '' : fnamemodify(bufname(nr), ':p')}
  " Über etwa 1 MB nicht mehr.
  if line2byte(line('$') + 1) > 1000000
    let message.tooBig = v:true
  else
    let message.text = join(getline(1, '$'), "\n")
  endif
  let s:preview_content = message
  call ch_sendexpr(s:channel, message)
endfunction

function! s:Report(message) abort
  let state = json_encode(a:message)
  if state !=# get(s:reported, a:message.event, '')
    let s:reported[a:message.event] = state
    call ch_sendexpr(s:channel, a:message)
  endif
endfunction

" Für die Tabs.
function! s:Buffers() abort
  let list = map(s:FileBuffers(), {_, b -> {'nr': b.bufnr, 'name': b.name,
        \ 'modified': b.changed ? v:true : v:false}})
  return {'event': 'buffers', 'list': list, 'current': bufnr('%')}
endfunction

" Für die Statusleiste: das aktive Fenster. Zeile 0 heisst: nichts anzeigen.
function! s:Status() abort
  " Hintergrundfarbe des Farbschemas, "" wenn es keine hat.
  let background = &termguicolors ? synIDattr(hlID('Normal'), 'bg#', 'gui') : ''
  let status = {'event': 'status', 'line': 0, 'background': background,
        \ 'scheme': get(g:, 'colors_name', ''), 'theme': s:Theme(background)}
  if &buftype ==# 'terminal'
    return status
  endif
  " Spalte wie auf dem Bildschirm, Tabulatoren zählen also ausgeschrieben.
  return extend(status, {'line': line('.'),
        \ 'isMarkdown': s:IsMarkdown(bufnr('%')) ? v:true : v:false,
        \ 'column': strdisplaywidth(strpart(getline('.'), 0, col('.') - 1)) + 1,
        \ 'encoding': &fileencoding ==# '' ? &encoding : &fileencoding,
        \ 'bom': &bomb ? v:true : v:false,
        \ 'format': &fileformat, 'filetype': &filetype})
endfunction

" Soll der Rahmen um Vim hell oder dunkel sein?
function! s:Theme(background) abort
  if !&termguicolors
    return &background
  endif
  " Ohne eigene Farbe ist das Terminal schwarz.
  if a:background !~# '^#\x\{6}$'
    return 'dark'
  endif
  let [r, g, b] = map([1, 3, 5], {_, i -> str2nr(strpart(a:background, i, 2), 16)})
  return (299 * r + 587 * g + 114 * b) / 1000 < 128 ? 'dark' : 'light'
endfunction

function! s:StartColors() abort
  " Merken, was die vimrc eingestellt hat, für "Wie in der vimrc".
  let s:vimrc_colors = get(g:, 'colors_name', '')
  let s:vimrc_background = &background
  if s:choice !=# ''
    call s:Apply(s:choice, s:choice_background)
  endif
  call s:ReportColors(v:false)
  call s:FindThemes()
endfunction

" Startet im Hintergrund ein zweites Vim, das die Schemas einteilt.
function! s:FindThemes() abort
  if !has('job') || s:themes_script ==# ''
    return
  endif
  let result = tempname()
  call job_start([v:progpath, '-N', '-es', '-u', 'NONE', '-i', 'NONE', '-S', s:themes_script], {
        \ 'in_io': 'null', 'out_io': 'null', 'err_io': 'null',
        \ 'env': {'VIMFRAME_RESULT': result,
        \         'VIMFRAME_RTP': &runtimepath, 'VIMFRAME_PP': &packpath},
        \ 'exit_cb': {job, status -> s:ThemesFound(result)}})
endfunction

function! s:ThemesFound(result) abort
  try
    let s:themes = json_decode(join(readfile(a:result), ''))
  catch
    " Ohne Ergebnis stehen alle Schemas in beiden Listen.
    return
  endtry
  call delete(a:result)
  call s:ReportColors(v:false)
endfunction

" Schemas für ein Aussehen. Noch nicht eingeteilte zählen zu beiden.
function! s:SchemesFor(theme) abort
  return filter(getcompletion('', 'color'),
        \ {_, name -> !has_key(s:themes, name) || has_key(s:themes[name], a:theme)})
endfunction

" Für das Menü; save: die Wahl ist neu und soll gemerkt werden.
function! s:ReportColors(save) abort
  if ch_status(s:channel) ==# 'open'
    call ch_sendexpr(s:channel, {'event': 'colors',
          \ 'light': s:SchemesFor('light'), 'dark': s:SchemesFor('dark'),
          \ 'choice': s:choice,
          \ 'choiceBackground': s:choice_background, 'save': a:save})
  endif
endfunction

" Wendet ein Farbschema an, wenn Vim es kennt. background: "dark", "light"
" oder "" (unverändert).
function! s:Apply(name, background) abort
  if index(getcompletion('', 'color'), a:name) < 0
    return 0
  endif
  try
    if a:background ==# 'dark' || a:background ==# 'light'
      " Ohne Namen lädt Vim hier nicht zuerst das bisherige Schema neu.
      unlet! g:colors_name
      let &background = a:background
    endif
    execute 'colorscheme' a:name
  catch
    echohl ErrorMsg | echomsg 'vimframe: ' . v:exception | echohl None
    return 0
  endtry
  return 1
endfunction

function! s:VimrcColors() abort
  if s:vimrc_colors !=# ''
    call s:Apply(s:vimrc_colors, s:vimrc_background)
    return
  endif
  " Die vimrc wählt keines: zurück zu Vims eigenen Farben.
  unlet! g:colors_name
  let &background = s:vimrc_background
  highlight clear
  if exists('g:syntax_on')
    syntax reset
  endif
endfunction

" Farbschema aus dem Menü, "" heisst: wie in der vimrc. theme sagt, aus
" welcher Liste ("light" oder "dark"). Der Modus bleibt.
function! VimframeColors(name, theme) abort
  " Während einer Rückfrage nicht dazwischenreden.
  if mode(1)[0] ==# 'r'
    return
  endif
  if a:name ==# ''
    call s:VimrcColors()
    let [s:choice, s:choice_background] = ['', '']
  else
    " Das 'background', mit dem das Schema so aussieht wie gewünscht.
    let background = get(get(s:themes, a:name, {}), a:theme, a:theme)
    if !s:Apply(a:name, background)
      return
    endif
    let [s:choice, s:choice_background] = [a:name, background]
  endif
  call s:ReportColors(v:true)
  redraw!
endfunction

" Führt eine Zuordnung im Normalmodus aus, egal in welchem Modus Vim ist.
function! s:FromNormalMode(keys) abort
  " Wartet Vim auf eine Antwort, würde der Befehl dazwischenfunken.
  if mode(1)[0] ==# 'r'
    return
  endif
  call feedkeys("\<C-\>\<C-N>", 'n')
  call feedkeys(a:keys, 'm')
endfunction

" Öffnet eine Datei, aufgerufen von vimframe.
function! VimframeOpen(path) abort
  let s:pending = fnamemodify(a:path, ':p')
  call s:FromNormalMode("\<Plug>(vimframe-open)")
endfunction

" Legt eine neue, leere Datei an, aufgerufen von vimframe.
function! VimframeNew() abort
  call s:FromNormalMode("\<Plug>(vimframe-new)")
endfunction

" Speichert die aktive Datei, aufgerufen von vimframe.
function! VimframeSave() abort
  call s:FromNormalMode("\<Plug>(vimframe-save)")
endfunction

" Speichert unter neuem Namen: bittet vimframe um den Dialog dazu.
function! VimframeSaveAs() abort
  call s:FromNormalMode("\<Plug>(vimframe-save-as)")
endfunction

" Antwort aus dem Dialog: Buffer nr als path speichern.
function! VimframeWrite(nr, path) abort
  let s:target = a:nr
  let s:pending = a:path
  call s:FromNormalMode("\<Plug>(vimframe-write)")
endfunction

" Zeigt eine offene Datei, aufgerufen von vimframe (Klick auf einen Tab).
function! VimframeShow(nr) abort
  let s:target = a:nr
  call s:FromNormalMode("\<Plug>(vimframe-show)")
endfunction

" Schliesst eine offene Datei, aufgerufen von vimframe (x auf einem Tab).
function! VimframeClose(nr) abort
  let s:target = a:nr
  call s:FromNormalMode("\<Plug>(vimframe-close)")
endfunction

" Anderer Ordner, aufgerufen von vimframe: alle Dateien schliessen, dann dorthin.
function! VimframeFolder(path) abort
  if mode(1)[0] ==# 'r'
    return
  endif
  let s:folder = a:path
  call s:FromNormalMode("\<Plug>(vimframe-folder)")
endfunction

nnoremap <silent> <Plug>(vimframe-restore) :<C-U>execute <SID>Restore()<CR>
nnoremap <silent> <Plug>(vimframe-folder) :<C-U>call <SID>Folder()<CR>
nnoremap <silent> <Plug>(vimframe-open) :<C-U>call <SID>Edit()<CR>
nnoremap <silent> <Plug>(vimframe-show) :<C-U>call <SID>Show()<CR>
nnoremap <silent> <Plug>(vimframe-close) :<C-U>call <SID>Close()<CR>
nnoremap <silent> <Plug>(vimframe-new) :<C-U>call <SID>New()<CR>
nnoremap <silent> <Plug>(vimframe-save) :<C-U>call <SID>Save()<CR>
nnoremap <silent> <Plug>(vimframe-save-as) :<C-U>call <SID>SaveAs()<CR>
nnoremap <silent> <Plug>(vimframe-write) :<C-U>call <SID>Write()<CR>

function! s:Edit() abort
  " Ist die Datei schon in einem Fenster sichtbar, dorthin wechseln.
  " (Erneutes :edit würde sie neu laden.)
  for nr in range(1, winnr('$'))
    let name = fnamemodify(bufname(winbufnr(nr)), ':p')
    if has('win32') ? name ==? s:pending : name ==# s:pending
      execute nr . 'wincmd w'
      return
    endif
  endfor

  call s:UseNormalWindow()
  " confirm: Vim fragt nach, statt wegen Änderungen abzubrechen.
  call s:Run('confirm edit ' . fnameescape(s:pending))
endfunction

function! s:New() abort
  call s:UseNormalWindow()
  " Ohne 'hidden' fragt Vim wie gewohnt wegen Änderungen.
  call s:Run('confirm enew')
endfunction

function! s:Save() abort
  " Ohne Namen kann Vim nicht schreiben: dann nach einem fragen.
  if &buftype ==# '' && bufname('%') ==# ''
    call s:SaveAs()
  else
    " update schreibt nur bei Änderungen, confirm fragt z. B. bei "nur lesen".
    call s:Run('confirm update')
  endif
endfunction

" Den Dialog zeigt vimframe, die Konsolenversion von Vim hat keinen.
function! s:SaveAs() abort
  call s:UseNormalWindow()
  call ch_sendexpr(s:channel, {'event': 'saveas', 'nr': bufnr('%'),
        \ 'dir': bufname('%') ==# '' ? getcwd() : expand('%:p:h'),
        \ 'name': expand('%:t')})
endfunction

function! s:Write() abort
  " Zeigt Vim inzwischen etwas anderes, nichts schreiben.
  if bufnr('%') != s:target
    return
  endif
  let unnamed = bufname('%') ==# ''
  let last = bufnr('$')
  " confirm: Vim fragt, bevor es eine andere Datei überschreibt.
  call s:Run('confirm saveas ' . fnameescape(s:pending))
  " :saveas merkt sich den alten Namen als eigenen Buffer. War keiner da,
  " bliebe ein leerer Tab zurück.
  if unnamed
    for nr in range(last + 1, bufnr('$'))
      if bufexists(nr) && bufname(nr) ==# '' && !bufloaded(nr)
        execute 'bwipeout' nr
      endif
    endfor
  endif
  " Für den Dateibaum: vielleicht ist eine Datei dazugekommen.
  call ch_sendexpr(s:channel, {'event': 'written'})
endfunction

" Führt einen Befehl aus, bei dem Vim nachfragen kann.
function! s:Run(command) abort
  try
    execute a:command
    " Sonst wartet Vim nach der Rückfrage auf ENTER.
    redraw
  catch /:E\%(37\|516\):/
    " In der Rückfrage abgebrochen: keine Fehlermeldung nötig.
    redraw
  catch /^Vim/
    echohl ErrorMsg
    echomsg substitute(v:exception, '^Vim\%((\a\+)\)\=:', '', '')
    echohl None
  endtry
endfunction

" Nicht in Hilfe-, Terminal- oder Quickfix-Fenster öffnen.
function! s:UseNormalWindow() abort
  if &buftype ==# '' || &buftype ==# 'acwrite'
    return
  endif
  let normal = filter(range(1, winnr('$')),
        \ {_, nr -> getbufvar(winbufnr(nr), '&buftype') ==# ''})
  if empty(normal)
    new
  else
    execute normal[0] . 'wincmd w'
  endif
endfunction

function! s:Show() abort
  if !buflisted(s:target) || bufnr('%') == s:target
    return
  endif
  " Schon in einem Fenster sichtbar: dorthin wechseln.
  if bufwinnr(s:target) > 0
    execute bufwinnr(s:target) . 'wincmd w'
    return
  endif
  call s:UseNormalWindow()
  " Ohne 'hidden' fragt Vim hier wie gewohnt wegen Änderungen.
  call s:Run('confirm buffer ' . s:target)
endfunction

" Wie :bdelete, aber die Fenster bleiben und zeigen eine andere Datei.
function! s:Close() abort
  let nr = s:target
  if !buflisted(nr)
    return
  endif
  let numbers = map(s:FileBuffers(), {_, b -> b.bufnr})
  let others = filter(copy(numbers), {_, n -> n != nr})
  if empty(others)
    call s:Run('confirm bdelete ' . nr)
    return
  endif
  " Ersatz ist der rechte Nachbar in den Tabs, sonst der linke.
  let right = filter(copy(others), {_, n -> n > nr})
  let other = empty(right) ? others[-1] : right[0]

  " Fragt Vim gleich wegen Änderungen, soll die Datei dabei zu sehen sein.
  let before = 0
  if getbufvar(nr, '&modified') && bufwinnr(nr) < 0
    call s:UseNormalWindow()
    let before = bufnr('%')
    execute 'hide buffer' nr
    redraw
  endif

  let windows = win_findbuf(nr)
  for id in windows
    call win_execute(id, 'hide buffer ' . other)
  endfor
  call s:Run('confirm bdelete ' . nr)
  if buflisted(nr)
    " Abgebrochen: alles wieder zeigen wie vorher.
    for id in windows
      call win_execute(id, 'hide buffer ' . nr)
    endfor
  elseif before && buflisted(before)
    execute 'hide buffer' before
  endif
endfunction

" Bricht man eine Rückfrage ab, bleibt alles beim alten Ordner.
function! s:Folder() abort
  " Während einer Rückfrage kann schon der nächste Aufruf kommen.
  let path = s:folder
  let s:switching = 1
  try
    if !s:CloseAll()
      return
    endif
    call VimframeCd(path)
    " Die Vorschau fängt von vorn an.
    let s:preview_file = []
    let s:previewed = []
    let s:preview_content = {}
    call ch_sendexpr(s:channel, {'event': 'folder', 'name': path})
  finally
    let s:switching = 0
  endtry
endfunction

" Schliesst alle Dateien, zuerst die geänderten: wird bei ihnen abgebrochen,
" bleiben die übrigen offen. 0: abgebrochen.
function! s:CloseAll() abort
  for file in sort(s:FileBuffers(), {a, b -> b.changed - a.changed})
    let s:target = file.bufnr
    call s:Close()
    if buflisted(file.bufnr) && getbufvar(file.bufnr, '&modified')
      return 0
    endif
  endfor
  return 1
endfunction

" Arbeitsordner wechseln, aufgerufen von vimframe.
function! VimframeCd(path) abort
  execute 'cd' fnameescape(a:path)
endfunction

call s:Connect($VIMFRAME_ADDR, $VIMFRAME_TOKEN)

" Programme, die aus Vim gestartet werden, sollen das Token nicht sehen.
unlet $VIMFRAME_ADDR $VIMFRAME_TOKEN $VIMFRAME_SCRIPT
unlet $VIMFRAME_COLORS $VIMFRAME_BACKGROUND $VIMFRAME_THEMES $VIMFRAME_LANG
unlet! $VIMFRAME_RESTORE

let &cpo = s:cpo_save
unlet s:cpo_save
