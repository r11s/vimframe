" themes.vim: runs in a second, invisible Vim, started by vimframe.vim
" (s:FindThemes), and finds out which color schemes look light and which dark.
" So the Vim in the window stays untouched.
"
" The result is written as JSON to the file $VIMFRAME_RESULT.

let &runtimepath = $VIMFRAME_RTP
let &packpath = $VIMFRAME_PP
silent! set t_Co=256
silent! set termguicolors

" A scheme that sets no colors at all for Normal (Vim's "default" is one) leaves
" them to the terminal, which here draws white on black. gvim draws black on white
" for a light 'background' and white on black for a dark one. So does this, and
" the scheme gets a light and a dark look. vimframe.vim has the same function.
function! s:FillNormal() abort
  let id = hlID('Normal')
  for [what, mode] in [['bg#', 'gui'], ['fg#', 'gui'], ['bg', 'cterm'], ['fg', 'cterm']]
    if synIDattr(id, what, mode) !=# ''
      return
    endif
  endfor
  if &background ==# 'light'
    highlight Normal guibg=#ffffff guifg=#000000
  else
    highlight Normal guibg=#000000 guifg=#ffffff
  endif
endfunction

" Vim's scheme "default" starts with ":set background&", which gives back the
" guessed value and so cancels a choice of light or dark. This does what that
" scheme does, without that line. vimframe.vim has the same function.
function! s:LoadDefault() abort
  highlight clear
  if exists('g:syntax_on')
    syntax reset
  endif
  let g:colors_name = 'default'
  doautocmd <nomodeline> ColorScheme default
endfunction

" "light" or "dark", by the background of the loaded scheme.
function! s:Look() abort
  let color = synIDattr(hlID('Normal'), 'bg#', 'gui')
  " Some schemes give the color by name.
  if color !~# '^#'
    let color = get(get(v:, 'colornames', {}), tolower(color), '')
  endif
  " Without an own color the terminal stays black.
  if color !~# '^#\x\{6}$'
    return 'dark'
  endif
  let [r, g, b] = map([1, 3, 5], {_, i -> str2nr(strpart(color, i, 2), 16)})
  return (299 * r + 587 * g + 114 * b) / 1000 < 128 ? 'dark' : 'light'
endfunction

" Per scheme: which looks it has and with which 'background'. Every scheme is
" loaded once with each of the two.
"
" Example: {'retrobox': {'light': 'light', 'dark': 'dark'}}
let s:result = {}
for s:name in getcompletion('', 'color')
  let s:looks = {}
  for s:background in ['light', 'dark']
    try
      unlet! g:colors_name
      highlight clear
      let &background = s:background
      " In Neovim "default" is its own scheme (colorscheme default).
      if s:name ==# 'default' && !has('nvim')
        call s:LoadDefault()
      else
        execute 'colorscheme' s:name
      endif
      call s:FillNormal()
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
