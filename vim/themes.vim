" Läuft in einem zweiten, unsichtbaren Vim (gestartet von vimframe.vim) und
" stellt fest, welche Farbschemas hell und welche dunkel aussehen. So bleibt
" das Vim im Fenster unberührt.

let &runtimepath = $VIMFRAME_RTP
let &packpath = $VIMFRAME_PP
silent! set t_Co=256
silent! set termguicolors

" "light" oder "dark", je nach Hintergrund des geladenen Schemas.
function! s:Look() abort
  let color = synIDattr(hlID('Normal'), 'bg#', 'gui')
  " Manche Schemas nennen die Farbe beim Namen.
  if color !~# '^#'
    let color = get(get(v:, 'colornames', {}), tolower(color), '')
  endif
  " Ohne eigene Farbe bleibt das Terminal schwarz.
  if color !~# '^#\x\{6}$'
    return 'dark'
  endif
  let [r, g, b] = map([1, 3, 5], {_, i -> str2nr(strpart(color, i, 2), 16)})
  return (299 * r + 587 * g + 114 * b) / 1000 < 128 ? 'dark' : 'light'
endfunction

" Je Schema: welches Aussehen es gibt und mit welchem 'background'.
" Beispiel: {'retrobox': {'light': 'light', 'dark': 'dark'}}
let s:result = {}
for s:name in getcompletion('', 'color')
  let s:looks = {}
  for s:background in ['light', 'dark']
    try
      unlet! g:colors_name
      highlight clear
      let &background = s:background
      execute 'colorscheme' s:name
      let s:look = s:Look()
      if !has_key(s:looks, s:look) || s:look ==# s:background
        let s:looks[s:look] = s:background
      endif
    catch
    endtry
  endfor
  if !empty(s:looks)
    let s:result[s:name] = s:looks
  endif
endfor
call writefile([json_encode(s:result)], $VIMFRAME_RESULT)
qall!
