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
  augroup END
endfunction

" Meldet die aktive Datei an vimframe.
function! s:ReportFile() abort
  if ch_status(s:channel) ==# 'open'
    call ch_sendexpr(s:channel, {'event': 'file', 'name': expand('%:p')})
  endif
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

" Speichert die aktive Datei, aufgerufen von vimframe.
function! VimframeSave() abort
  call s:FromNormalMode("\<Plug>(vimframe-save)")
endfunction

nnoremap <silent> <Plug>(vimframe-open) :<C-U>call <SID>Edit()<CR>
" update schreibt nur bei Änderungen, confirm fragt z. B. bei "nur lesen".
nnoremap <silent> <Plug>(vimframe-save) :<C-U>confirm update<CR>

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

  " Nicht in Hilfe-, Terminal- oder Quickfix-Fenster öffnen.
  if &buftype !=# ''
    let normal = filter(range(1, winnr('$')),
          \ {_, nr -> getbufvar(winbufnr(nr), '&buftype') ==# ''})
    if empty(normal)
      new
    else
      execute normal[0] . 'wincmd w'
    endif
  endif

  " confirm: Vim fragt nach, statt wegen Änderungen abzubrechen.
  execute 'confirm edit' fnameescape(s:pending)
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
