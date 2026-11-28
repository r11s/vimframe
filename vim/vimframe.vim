" vimframe: Verbindung zwischen Vim und der Oberfläche.
" Wird von vimframe beim Start geladen, die vimrc bleibt unverändert.

if exists('g:loaded_vimframe') || !has('channel') || empty($VIMFRAME_ADDR)
  finish
endif
let g:loaded_vimframe = 1

let s:cpo_save = &cpo
set cpo&vim

function! s:Connect(addr, token) abort
  let s:channel = ch_open(a:addr, {'mode': 'json', 'waittime': 2000})
  if ch_status(s:channel) !=# 'open'
    echohl WarningMsg | echomsg 'vimframe: keine Verbindung' | echohl None
    return
  endif
  call ch_sendexpr(s:channel, {'event': 'hello', 'token': a:token})

  augroup vimframe
    autocmd!
    autocmd VimEnter,BufEnter,BufFilePost,BufWritePost * call s:ReportFile()
    " Immer wenn Vim auf Eingaben wartet: so entgeht Tabs und Statusleiste
    " keine Änderung, auch nicht an 'modified' (dafür hat Vim kein Ereignis).
    autocmd SafeState,SafeStateAgain * call s:ReportState()
  augroup END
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
  if &buftype ==# 'terminal'
    return {'event': 'status', 'line': 0, 'background': background}
  endif
  " Spalte wie auf dem Bildschirm, Tabulatoren zählen also ausgeschrieben.
  return {'event': 'status', 'line': line('.'),
        \ 'column': strdisplaywidth(strpart(getline('.'), 0, col('.') - 1)) + 1,
        \ 'encoding': &fileencoding ==# '' ? &encoding : &fileencoding,
        \ 'bom': &bomb ? v:true : v:false,
        \ 'format': &fileformat, 'filetype': &filetype,
        \ 'background': background}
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

" Arbeitsordner wechseln, aufgerufen von vimframe.
function! VimframeCd(path) abort
  execute 'cd' fnameescape(a:path)
endfunction

call s:Connect($VIMFRAME_ADDR, $VIMFRAME_TOKEN)

" Programme, die aus Vim gestartet werden, sollen das Token nicht sehen.
unlet $VIMFRAME_ADDR $VIMFRAME_TOKEN $VIMFRAME_SCRIPT

let &cpo = s:cpo_save
unlet s:cpo_save
