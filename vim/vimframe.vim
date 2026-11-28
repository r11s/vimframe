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

call s:Connect($VIMFRAME_ADDR, $VIMFRAME_TOKEN)

" Programme, die aus Vim gestartet werden, sollen das Token nicht sehen.
unlet $VIMFRAME_ADDR $VIMFRAME_TOKEN $VIMFRAME_SCRIPT

let &cpo = s:cpo_save
unlet s:cpo_save
