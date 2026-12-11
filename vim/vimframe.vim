" VimFrame: the Vim side of the connection between Vim and the user interface.
" VimFrame loads this script when it starts Vim; the vimrc stays unchanged.
"
" It does two things:
"   - it reports what changes in Vim (active file, open files, cursor, ...)
"     with s:Send(). vimlink.go receives these messages.
"   - it carries out commands. VimFrame calls the functions whose names start
"     with "Vimframe" through the channel.
"
" Parts of this file, from top to bottom:
"   connecting, last session, reports, reading view, color schemes, contrast,
"   line numbers and cursor line, commands (open, save, close, ...)
"
" Without a connection address (a Vim started in the normal way) it does
" nothing.

if exists('g:loaded_vimframe') || !(has('channel') || has('nvim')) || empty($VIMFRAME_ADDR)
  finish
endif
let g:loaded_vimframe = 1

" Use Vim's own defaults for 'cpoptions' while this script is read, so line
" continuation works whatever the user has set. Restored at the very end.
let s:cpo_save = &cpo
set cpo&vim

" Color scheme chosen in the menu, remembered by VimFrame ("": none).
let s:choice = $VIMFRAME_COLORS
let s:choice_background = $VIMFRAME_BACKGROUND

" Language of VimFrame, for the messages of this script.
let s:german = $VIMFRAME_LANG ==# 'de'
" The script themes.vim, and what it found out: which schemes look light or
" dark (see s:FindThemes).
let s:themes_script = $VIMFRAME_THEMES
let s:themes = {}

" Line numbers and cursor line chosen in the menu ({}: as in the vimrc), see
" s:ApplyView().
let s:view = $VIMFRAME_VIEW !=# '' ? json_decode($VIMFRAME_VIEW) : {}

" The last session of VimFrame: folder, files, cursor (JSON), "" without.
let s:restore = $VIMFRAME_RESTORE
" Until the session is restored, Vim reports nothing when it quits: otherwise
" the remembered session would be lost.
let s:restoring = s:restore !=# ''
let s:cursor = {}    " cursor per buffer, remembered when leaving it
let s:jump = {}      " where to jump when first shown

" s:busy is 1 from a command of VimFrame until Vim waits for input again,
" s:failed is 1 if that command ended with an error (see s:Busy).
let s:busy = 0
let s:failed = 0

" --- The connection ---
"
" Vim has channels (ch_open() and others), Neovim has not. Vim connects with
" ch_open() in JSON mode. Neovim connects with sockconnect() and speaks the
" same JSON, one message per line: VimFrame sends ["ex", ...], ["redraw", ...]
" and ["call", ...] (s:Command carries them out), this script sends
" [0, {event}] (what ch_sendexpr() sends in Vim). Everything else in this file
" only uses s:Open(), s:IsOpen() and s:Send(); for Vim they do what the plain
" calls did.
let s:nvim = has('nvim')
let s:nvim_open = 0    " Neovim: the connection is open
let s:nvim_rest = ['']  " Neovim: what was received, the last item may be partial

" Connects to VimFrame. Returns 1 if that worked.
function! s:Open(addr) abort
  if !s:nvim
    let s:channel = ch_open(a:addr, {'mode': 'json', 'waittime': 2000})
    return ch_status(s:channel) ==# 'open'
  endif
  let id = 0
  try
    let id = sockconnect('tcp', a:addr, {'on_data': function('s:Received')})
  catch
    let id = 0
  endtry
  let s:channel = id
  let s:nvim_open = id > 0
  return s:nvim_open
endfunction

" Is the connection open?
function! s:IsOpen() abort
  if s:nvim
    return s:nvim_open
  endif
  return ch_status(s:channel) ==# 'open'
endfunction

" Sends a message to VimFrame.
function! s:Send(message) abort
  if !s:nvim
    call ch_sendexpr(s:channel, a:message)
    return
  endif
  try
    call chansend(s:channel, json_encode([0, a:message]) . "\n")
  catch
    let s:nvim_open = 0
  endtry
endfunction

" Neovim only: data came in. The data is a list of pieces split at the line
" breaks, the first and the last may be partial; ['']  means the end.
function! s:Received(id, data, name) abort
  if a:data ==# ['']
    let s:nvim_open = 0
    return
  endif
  let s:nvim_rest[-1] .= a:data[0]
  call extend(s:nvim_rest, a:data[1:])
  while len(s:nvim_rest) > 1
    let line = remove(s:nvim_rest, 0)
    if line !=# ''
      call s:Command(line)
    endif
  endwhile
endfunction

" Neovim only: carries out one command of VimFrame, as Vim does for its channel.
function! s:Command(line) abort
  try
    let message = json_decode(a:line)
    let kind = message[0]
    if kind ==# 'ex'
      execute message[1]
    elseif kind ==# 'redraw'
      if get(message, 1, '') ==# 'force'
        redraw!
      else
        redraw
      endif
    elseif kind ==# 'call'
      call call(message[1], get(message, 2, []))
    endif
  catch
    echohl ErrorMsg
    echomsg v:exception
    echohl None
  endtry
endfunction

" --- Connecting ---
"
" Connects to VimFrame, sends the token as first message ("hello") and sets up
" the autocommands that report changes. Called once, at the end of this file.
function! s:Connect(addr, token) abort
  if !s:Open(a:addr)
    echohl WarningMsg
    echomsg 'VimFrame: ' . (s:german ? 'keine Verbindung' : 'no connection')
    echohl None
    return
  endif
  call s:Send({'event': 'hello', 'token': a:token})

  augroup vimframe
    autocmd!
    " Only after the vimrc and the plugins; ++nested so their ColorScheme
    " autocommands run.
    autocmd VimEnter * ++nested call s:StartColors()
    autocmd VimEnter * call s:StartView()
    autocmd VimEnter * call s:GuiAttrs()
    autocmd VimEnter * call s:Mouse(v:true)
    autocmd VimEnter * call s:TagClick()
    autocmd VimEnter * call s:ShiftClick()
    autocmd VimEnter * call s:AdjustCursorLine()
    " The packages are in 'runtimepath' only now.
    autocmd VimEnter * call VimframeHelpInfo()
    autocmd ColorScheme * call s:FillNormal() | call s:GuiAttrs() | call s:AdjustCursorLine()
    autocmd OptionSet background,termguicolors call s:GuiAttrs() | call s:AdjustCursorLine()
    autocmd OptionSet background call s:GuardBackground()
    if exists('##TermResponseAll')
      autocmd TermResponseAll * call s:GuardCheck()
    endif
    autocmd BufWinEnter * call s:Jump(str2nr(expand('<abuf>')))
    autocmd BufReadPost * call s:Reread(str2nr(expand('<abuf>')))
    autocmd BufEnter * call s:ViewShown(str2nr(expand('<abuf>')))
    autocmd FileType * call s:ViewFiletype()
    autocmd WinNew * call s:ViewSplit()
    " The shape of the cursor follows the mode at once.
    if exists('##ModeChanged')
      autocmd ModeChanged * call s:ReportMode()
    endif
    autocmd BufLeave * let s:cursor[expand('<abuf>')] = [line('.'), col('.')]
    autocmd VimLeavePre * call s:ReportSession()
    autocmd VimEnter,BufEnter,BufFilePost,BufWritePost * call s:ReportFile()
    autocmd BufWritePost,ShellCmdPost * call s:TreeChanged()
    " Every time Vim waits for input: so tabs and status bar miss no change, not
    " even of 'modified' (Vim has no event for that).
    autocmd SafeState * call s:ReportState()
    if exists('##SafeStateAgain')
      autocmd SafeStateAgain * call s:ReportState()
    endif
    " Before :qall asks about changes.
    autocmd ExitPre * call s:Busy()
  augroup END
endfunction

" --- Where the help files are ---
"
" Sends where Vim's help files are ("runtime"), for the Vim help in the browser:
" the folder of Vim itself, the translations (files tags-xx in 'runtimepath', for
" example in a package) and the option 'helplang'. Called at VimEnter and by
" VimFrame each time the help is opened, so a later change applies too.
function! VimframeHelpInfo() abort
  if !s:IsOpen()
    return
  endif
  call s:Send({'event': 'runtime', 'dir': $VIMRUNTIME,
        \ 'tags': globpath(&runtimepath, 'doc/tags-??', 0, 1),
        \ 'lang': exists('&helplang') ? &helplang : ''})
endfunction

" --- Last session ---
"
" Called by VimFrame after the greeting (vimlink.go, serve). Not already at
" VimEnter: the greeting would otherwise overwrite a question about a swap
" file.
function! VimframeRestore() abort
  if s:restoring
    call s:FromNormalMode("\<Plug>(vimframe-restore)")
  endif
endfunction

" Opens folder and files from last time. Returns the command that shows the
" active file; the mapping <Plug>(vimframe-restore) runs it. So if there is a
" swap file, Vim asks as when opening by hand.
function! s:Restore() abort
  if !s:restoring
    return ''
  endif
  let last = json_decode(s:restore)
  if last.folder !=# '' && isdirectory(last.folder)
    execute 'cd' fnameescape(last.folder)
  endif

  " The empty buffer Vim starts with when no file is given.
  let s:unused = bufname('%') ==# '' && &buftype ==# '' && !&modified
        \ && line('$') == 1 && getline(1) ==# '' ? bufnr('%') : 0
  " First put all files into the buffer list, in the order of the tabs.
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
  " Go on once Vim waits for input again, also after a question.
  autocmd vimframe SafeState * ++once call s:Restored()
  return 'buffer ' . (active ? active : first)
endfunction

" The files are open: remove the empty buffer from the start.
function! s:Restored() abort
  if s:unused && bufexists(s:unused) && s:unused != bufnr('%')
    execute 'bwipeout' s:unused
  endif
  let s:restoring = 0
endfunction

" When a restored file is shown for the first time, puts the cursor where it
" was (autocommand BufWinEnter).
function! s:Jump(nr) abort
  if has_key(s:jump, a:nr) && a:nr == bufnr('%')
    let [lnum, column] = remove(s:jump, a:nr)
    call cursor(min([lnum, line('$')]), column)
    normal! zv
  endif
endfunction

" Vim is quitting: sends the open files and their cursor positions for the
" next start ("session"). VimFrame saves them (session.go).
function! s:ReportSession() abort
  if s:restoring || !s:IsOpen()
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
  " If the active window shows e.g. the help, the file next to it counts.
  let active = ''
  for nr in [bufnr('%')] + tabpagebuflist()
    if buflisted(nr) && s:IsFile(nr) && bufname(nr) !=# ''
      let active = getbufinfo(nr)[0].name
      break
    endif
  endfor
  call s:Send({'event': 'session', 'files': files, 'active': active})
endfunction

" --- Reports ---
"
" Reports the active file ("file"): for the title and the file tree.
function! s:ReportFile() abort
  if s:IsOpen()
    call s:Send({'event': 'file', 'name': expand('%:p')})
  endif
endfunction

" The open files as getbufinfo() lists them, without help, terminal, quickfix
" and similar buffers.
function! s:FileBuffers() abort
  return filter(getbufinfo({'buflisted': 1}),
        \ {_, b -> index(['', 'acwrite'], getbufvar(b.bufnr, '&buftype')) >= 0})
endfunction

" What was reported last, per kind of message (see s:Report).
let s:reported = {}
" Reports open files and cursor, but only what has changed. Runs whenever Vim
" waits for input.
function! s:ReportState() abort
  if !s:IsOpen()
    return
  endif
  call s:Report(s:Buffers())
  call s:Report(s:Status())
  " Last, so that VimFrame knows the new state by now.
  if s:busy
    let s:busy = 0
    call s:Send(
          \ {'event': 'idle', 'failed': s:failed ? v:true : v:false})
  endif
endfunction

" Vim has changed the mode: report it, but nothing else. (s:ReportState would
" also end a running command, see s:Busy.)
function! s:ReportMode() abort
  if s:IsOpen()
    call s:Report(s:Status())
  endif
endfunction

" Tells VimFrame that a command starts during which Vim may ask a question
" ("busy"). "idle" follows when Vim waits for input again, which it does not
" while a question is open. So VimFrame knows when to uncover Vim, if the
" reading view lies over it.
function! s:Busy() abort
  if !s:busy && s:IsOpen()
    let s:busy = 1
    let s:failed = 0
    call s:Send({'event': 'busy'})
  endif
endfunction

" --- Reading view ---
"
" The reading view shows a Markdown or HTML file formatted in place of Vim.
"
" Is buffer nr a file (not help, terminal, quickfix, ...)?
function! s:IsFile(nr) abort
  return index(['', 'acwrite'], getbufvar(a:nr, '&buftype')) >= 0
endfunction

" Is buffer nr a Markdown file, by 'filetype' or by its name?
function! s:IsMarkdown(nr) abort
  return s:IsFile(a:nr) && (getbufvar(a:nr, '&filetype') ==# 'markdown'
        \ || bufname(a:nr) =~? '\.\(md\|markdown\|mdown\|mkd\|mkdn\)$')
endfunction

" Is buffer nr an HTML file, by 'filetype' or by its name?
function! s:IsHTML(nr) abort
  return s:IsFile(a:nr) && (index(['html', 'xhtml'], getbufvar(a:nr, '&filetype')) >= 0
        \ || bufname(a:nr) =~? '\.\(html\|htm\|xhtml\)$')
endfunction

" Is buffer nr an image file? VimFrame shows the file itself, so it must exist.
function! s:IsImage(nr) abort
  return s:IsFile(a:nr) && bufname(a:nr) =~? '\.\(png\|jpe\?g\|gif\|webp\|bmp\|ico\|avif\)$'
        \ && filereadable(bufname(a:nr))
endfunction

" Is buffer nr a binary file? Then its text has NUL bytes, which getbufline()
" gives as "\n". The answer is found once after reading the file, so that editing,
" for example with :%!xxd, does not change it. VimFrame shows the file itself,
" so it must exist.
let s:binary = {}
function! s:IsBinary(nr) abort
  if !s:IsFile(a:nr) || !bufloaded(a:nr) || !filereadable(bufname(a:nr))
    return 0
  endif
  if !has_key(s:binary, a:nr)
    let s:binary[a:nr] = match(getbufline(a:nr, 1, 1000), "\n") >= 0
  endif
  return s:binary[a:nr]
endfunction

" The file of buffer nr has been read (again): look anew.
function! s:Reread(nr) abort
  if has_key(s:binary, a:nr)
    call remove(s:binary, a:nr)
  endif
endfunction

" Is buffer nr an SVG drawing? That is text, shown as a picture on demand.
function! s:IsSVG(nr) abort
  return s:IsFile(a:nr) && (getbufvar(a:nr, '&filetype') ==# 'svg'
        \ || bufname(a:nr) =~? '\.svg$')
endfunction

" Sends the text of the Markdown, HTML or SVG file nr ("reading"), if Vim still
" shows that file. Not for more than about 1 MB. Called by VimFrame.
function! VimframeRead(nr) abort
  if a:nr != bufnr('%') || !(s:IsMarkdown(a:nr) || s:IsHTML(a:nr) || s:IsSVG(a:nr)) || !s:IsOpen()
    return
  endif
  let message = {'event': 'reading', 'buffer': a:nr}
  if line2byte(line('$') + 1) > 1000000
    let message.tooBig = v:true
  else
    let message.text = join(getline(1, '$'), "\n")
  endif
  call s:Send(message)
endfunction

" Sends message only if it differs from the last one of its kind.
function! s:Report(message) abort
  let state = json_encode(a:message)
  if state !=# get(s:reported, a:message.event, '')
    let s:reported[a:message.event] = state
    call s:Send(a:message)
  endif
endfunction

" The message "buffers": the open files, for the tabs.
function! s:Buffers() abort
  let list = map(s:FileBuffers(), {_, b -> {'nr': b.bufnr, 'name': b.name,
        \ 'modified': b.changed ? v:true : v:false,
        \ 'markdown': s:IsMarkdown(b.bufnr) ? v:true : v:false,
        \ 'html': s:IsHTML(b.bufnr) ? v:true : v:false,
        \ 'image': s:IsImage(b.bufnr) ? v:true : v:false,
        \ 'svg': s:IsSVG(b.bufnr) ? v:true : v:false,
        \ 'binary': s:IsBinary(b.bufnr) ? v:true : v:false}})
  return {'event': 'buffers', 'list': list, 'current': bufnr('%')}
endfunction

" The message "status": the active window, for the status bar and the frame.
" Line 0 means: show nothing.
function! s:Status() abort
  " Background color of the color scheme, "" if it has none.
  let background = &termguicolors ? synIDattr(hlID('Normal'), 'bg#', 'gui') : ''
  let status = {'event': 'status', 'line': 0, 'background': background,
        \ 'scheme': get(g:, 'colors_name', ''), 'theme': s:Theme(background),
        \ 'mode': mode()}
  " For the menu: the options of the file. In help and the like those that new
  " files get.
  let file = s:IsFile(bufnr('%'))
  let status.number = (file ? &l:number : &g:number) ? v:true : v:false
  let status.relativeNumber = (file ? &l:relativenumber : &g:relativenumber)
        \ ? v:true : v:false
  let status.cursorLine = (file ? &l:cursorline : &g:cursorline) ? v:true : v:false
  let status.wrap = (file ? &l:wrap : &g:wrap) ? v:true : v:false
  let status.invisible = (file ? &l:list : &g:list) ? v:true : v:false
  let status.expandTab = (file ? &l:expandtab : &g:expandtab) ? v:true : v:false
  let status.hlSearch = &hlsearch ? v:true : v:false
  let status.ignoreCase = &ignorecase ? v:true : v:false
  let status.smartCase = &smartcase ? v:true : v:false
  let status.indent = file ? shiftwidth() : (&g:shiftwidth ? &g:shiftwidth : &g:tabstop)
  let status.spell = (file ? &l:spell : &g:spell) ? (file ? &l:spelllang : &g:spelllang) : ''
  let status.clipboard = &clipboard =~# 'unnamed' ? v:true : v:false
  let status.hasClipboard = has('clipboard') ? v:true : v:false
  let [status.cursorColor, status.cursorText] = s:CursorColors()
  let status.frame = s:FrameColors()
  if &buftype ==# 'terminal'
    return status
  endif
  " Column as on the screen, so tabs count with their full width.
  return extend(status, {'line': line('.'),
        \ 'column': strdisplaywidth(strpart(getline('.'), 0, col('.') - 1)) + 1,
        \ 'encoding': &fileencoding ==# '' ? &encoding : &fileencoding,
        \ 'bom': &bomb ? v:true : v:false,
        \ 'format': &fileformat, 'filetype': &filetype})
endfunction

" The colors the frame around Vim is drawn from (frame.js): background and text of
" Normal and an accent. Empty without 'termguicolors'; the frame then keeps its
" fixed colors.
function! s:FrameColors() abort
  if !&termguicolors
    return {}
  endif
  let [back, text] = s:NormalColors()
  " The accent: the first of these that can be seen on the background. Like
  " the colors of a theme for VS Code made from the scheme.
  let accent = ''
  for [group, what] in [['StatusLine', 'bg'], ['Title', 'fg'], ['Statement', 'fg'],
        \ ['Constant', 'fg'], ['Identifier', 'fg']]
    let color = s:GroupColor(group, what, back, text)
    if !empty(color) && s:Ratio(color, back) >= 3
      let accent = s:Hex(color)
      break
    endif
  endfor
  return {'back': s:Hex(back), 'text': s:Hex(text), 'accent': accent}
endfunction

" A color of a group as [r, g, b], [] if it has none. With the attribute reverse
" (StatusLine in many schemes) background and text change places.
function! s:GroupColor(group, what, back, text) abort
  let id = synIDtrans(hlID(a:group))
  let reverse = synIDattr(id, 'reverse', 'gui') ==# '1' || synIDattr(id, 'inverse', 'gui') ==# '1'
  if !reverse
    return s:Color(a:group, a:what)
  endif
  if a:what ==# 'bg'
    let color = s:Color(a:group, 'fg')
    return empty(color) ? a:text : color
  endif
  let color = s:Color(a:group, 'bg')
  return empty(color) ? a:back : color
endfunction

" --- Color schemes ---
"
" Shall the frame around Vim be "light" or "dark"? Decided by how bright the
" background color is.
function! s:Theme(background) abort
  if !&termguicolors
    return &background
  endif
  " Without an own color the terminal is black.
  if a:background !~# '^#\x\{6}$'
    return 'dark'
  endif
  let [r, g, b] = map([1, 3, 5], {_, i -> str2nr(strpart(a:background, i, 2), 16)})
  return (299 * r + 587 * g + 114 * b) / 1000 < 128 ? 'dark' : 'light'
endfunction

" At VimEnter: applies the color scheme chosen in the menu, reports the list
" of schemes and starts sorting them into light and dark.
function! s:StartColors() abort
  " Remember what the vimrc has set, for "As in vimrc".
  let s:vimrc_colors = get(g:, 'colors_name', '')
  let s:vimrc_background = &background
  if s:choice !=# ''
    call s:Apply(s:choice, s:choice_background)
    " The terminal answers Vim's question for its background color after this
    " (xterm.js says dark). Some versions of Vim then change 'background' and
    " load the scheme "default" again without any OptionSet event, which gives
    " back its dark look (seen with Vim 9.1.1752 of macOS). So for a short time
    " the choice is looked at again and set again if Vim has changed it.
    let s:guard = v:true
    call timer_start(3000, {-> s:GuardOff()})
    call timer_start(500, {-> s:GuardCheck()}, {'repeat': 6})
  endif
  call s:ReportColors(v:false)
  call s:FindThemes()
endfunction

" True for the first seconds after the start, see s:StartColors.
let s:guard = v:false

function! s:GuardOff() abort
  let s:guard = v:false
endfunction

" OptionSet for 'background': while the guard is on and Vim has changed it to
" something else than the choice, sets the choice again (after this option is
" set, therefore in a timer). Setting it ourselves gives the wanted value, so
" this does not repeat.
function! s:GuardBackground() abort
  if !s:guard || s:choice ==# '' || s:choice_background ==# ''
        \ || v:option_new ==# s:choice_background
    return
  endif
  call timer_start(0, {-> s:ReapplyChoice()})
endfunction

" Called by the timer and when the terminal has answered.
function! s:GuardCheck() abort
  if s:guard
    call timer_start(0, {-> s:ReapplyChoice()})
  endif
endfunction

function! s:ReapplyChoice() abort
  if s:choice ==# '' || s:choice_background ==# ''
    return
  endif
  if &background ==# s:choice_background
    " Vim may have loaded "default" again: its Normal has no colors then.
    if s:choice ==# 'default' && synIDattr(hlID('Normal'), 'bg#', 'gui') ==# ''
      call s:FillNormal()
      call s:GuiAttrs()
      call s:AdjustCursorLine()
      call s:Redraw(v:true)
    endif
    return
  endif
  call s:Apply(s:choice, s:choice_background)
  call s:ReportColors(v:false)
  call s:AdjustCursorLine()
  call s:Redraw(v:true)
endfunction

" Starts a second, invisible Vim in the background that runs themes.vim and
" writes its result to a temporary file. So the visible Vim stays untouched.
function! s:FindThemes() abort
  if !(has('job') || s:nvim) || s:themes_script ==# ''
    return
  endif
  let result = tempname()
  if s:nvim
    " Neovim has no job_start(); jobstart() does the same. "-es" runs the
    " script without a screen.
    call jobstart([v:progpath, '-es', '-u', 'NONE', '-i', 'NONE', '-S', s:themes_script], {
          \ 'env': {'VIMFRAME_RESULT': result,
          \         'VIMFRAME_RTP': &runtimepath, 'VIMFRAME_PP': &packpath},
          \ 'on_exit': {job, status, event -> s:ThemesFound(result)}})
    return
  endif
  call job_start([v:progpath, '-N', '-es', '-u', 'NONE', '-i', 'NONE', '-S', s:themes_script], {
        \ 'in_io': 'null', 'out_io': 'null', 'err_io': 'null',
        \ 'env': {'VIMFRAME_RESULT': result,
        \         'VIMFRAME_RTP': &runtimepath, 'VIMFRAME_PP': &packpath},
        \ 'exit_cb': {job, status -> s:ThemesFound(result)}})
endfunction

" The second Vim has finished: read the result and report the lists again.
" Without a result all schemes stay in both lists.
function! s:ThemesFound(result) abort
  try
    let s:themes = json_decode(join(readfile(a:result), ''))
  catch
    return
  endtry
  call delete(a:result)
  call s:ReportColors(v:false)
endfunction

" The color schemes for one look, "light" or "dark". Schemes not sorted yet
" count for both.
function! s:SchemesFor(theme) abort
  return filter(getcompletion('', 'color'),
        \ {_, name -> !has_key(s:themes, name) || has_key(s:themes[name], a:theme)})
endfunction

" Sends the lists and the choice for the menu ("colors"). save: the choice is
" new and VimFrame shall remember it.
function! s:ReportColors(save) abort
  if s:IsOpen()
    call s:Send({'event': 'colors',
          \ 'light': s:SchemesFor('light'), 'dark': s:SchemesFor('dark'),
          \ 'choice': s:choice,
          \ 'choiceBackground': s:choice_background, 'save': a:save})
  endif
endfunction

" A scheme that sets no colors at all for Normal (Vim's "default" is one) leaves
" them to the terminal, which here draws white on black. gvim draws black on white
" for a light 'background' and white on black for a dark one. So does this, and
" the scheme gets a light and a dark look. themes.vim has the same function.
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
" scheme does, without that line. themes.vim has the same function.
function! s:LoadDefault() abort
  highlight clear
  if exists('g:syntax_on')
    syntax reset
  endif
  let g:colors_name = 'default'
  doautocmd <nomodeline> ColorScheme default
endfunction

" --- Menu of the right mouse button ---
"
" The mouse as in Neovim: 'mousemodel' is "popup_setpos" (set at the start by
" mouseSetup in terminal.go, before the vimrc): the right button first moves the
" cursor to the click (a click in a selection keeps it, one outside ends it) and
" then opens the menu "PopUp". VimFrame does not make that menu in Vim, the window
" shows its own (app.js): cut, copy, paste, delete, select all, the entries of the
" menu Edit. Without a menu "PopUp" Vim does its part and shows nothing, and the
" mapping of <RightMouse> below (s:MapRightClick) tells VimFrame that a menu is
" wanted. A menu "PopUp" from the vimrc is left alone: then Vim shows that one.
"
" Insert and Command-line mode need a detour: there Vim does not use the text
" made for that mode. It types the text of Normal mode ahead, so keys made only
" for Insert mode do nothing, and ones made for Normal mode end up as typed text
" (it was "+gP in the text). So "Paste" and "Select All" look at the mode
" themselves, and the keys that Insert mode must get are typed ahead (feedkeys).
function! s:PopupPaste() abort
  " The system clipboard if Vim has access to it, else the unnamed register.
  let reg = has('clipboard') ? '+' : '"'
  if mode() =~# '^[iR]'
    " As it is, one undo step, the cursor after the text.
    call feedkeys("\<C-G>u\<C-R>\<C-O>" . reg, 'n')
  elseif mode() ==# 'c'
    call feedkeys("\<C-R>" . reg, 'n')
  else
    silent! execute 'normal! "' . reg . 'gP'
    call s:Redraw(v:false)
  endif
endfunction

function! s:PopupAll() abort
  if mode() =~# '^[iR]'
    call feedkeys("\<C-Home>\<C-O>VG", 'n')
  else
    " Now, not typed ahead: Vim on Windows works on typed-ahead keys only at the
    " next key when VimFrame has called in from outside (see s:PopupSelection).
    normal! ggVG
    call s:Redraw(v:false)
  endif
endfunction

" The entries for a selection. Select mode (selection with the mouse is Select
" mode with "behave mswin" or 'selectmode') is treated like Visual mode here,
" but in Select mode a typed character replaces the selection. So in Select mode
" the keys start with CTRL-G, which makes it Visual mode.
function! s:PopupSelection(what) abort
  let reg = has('clipboard') ? '"+' : '""'
  let keys = {'cut': reg . 'x', 'copy': reg . 'y', 'paste': reg . 'P',
        \ 'delete': '"_x', 'all': 'gg0oG$'}[a:what]
  " The keys are carried out now, with :normal. Typed ahead with feedkeys() they
  " were worked on only at the next key in Vim on Windows when VimFrame calls in
  " from outside (the window menu): the text showed up after pressing Esc.
  execute 'normal! ' . (mode() =~# "^[sS\<C-S>]" ? "\<C-G>" : '') . keys
  call s:Redraw(v:false)
endfunction

" Does VimFrame show the menu of the right button? Not if the vimrc has a menu
" "PopUp" of its own, and not with "Mouse as in Neovim" off (s:Mouse sets this).
let s:gui_menu = 0

" The right button was pressed and Vim has done its part. VimFrame is told
" whether there is a selection, so that cut, copy and delete can be grey.
function! s:RightClick() abort
  " Waiting for an answer or in a terminal window: as in VimframeEdit.
  if !s:gui_menu || mode() =~# '^[rt!]'
    return
  endif
  " v:true and v:false: a number would not fit the Go field (a bool).
  let selecting = mode() =~# "^[vVsS\<C-V>\<C-S>]" ? v:true : v:false
  call s:Send({'event': 'popup', 'selecting': selecting})
endfunction

" <RightMouse> does what it does, then <Cmd> tells VimFrame (which changes no
" mode, so the selection stays). A mapping from the vimrc is left alone.
function! s:MapRightClick() abort
  for [map, mode] in [['nnoremap', 'n'], ['xnoremap', 'x'], ['snoremap', 's'], ['inoremap', 'i']]
    if empty(maparg('<RightMouse>', mode))
      execute map '<silent> <RightMouse> <RightMouse><Cmd>call <SID>RightClick()<CR>'
    endif
  endfor
endfunction

" Pastes in Insert and Replace mode without typing keys ahead (as the Edit menu
" does when VimFrame calls in from outside): typed-ahead keys did not show up
" until the next key. The text goes into the lines directly and the cursor
" moves behind it. A register of lines (linewise) is pasted as CTRL-R does: its
" lines, each with a line break, in front of the rest of the line.
function! s:InsertPaste() abort
  let reg = has('clipboard') ? '+' : '"'
  let lines = getreg(reg, 1, v:true)
  if empty(lines)
    return
  endif
  let linewise = getregtype(reg) ==# 'V'
  let lnum = line('.')
  let line = getline(lnum)
  let before = strpart(line, 0, col('.') - 1)
  let after = strpart(line, col('.') - 1)
  if linewise
    let new = [before . lines[0]] + lines[1:] + [after]
    let at = [lnum + len(lines), 1]
  else
    let new = copy(lines)
    let new[0] = before . new[0]
    let at = [lnum + len(new) - 1, len(new[-1]) + 1]
    let new[-1] .= after
  endif
  call setline(lnum, new[0])
  call append(lnum, new[1:])
  call cursor(at[0], at[1])
  call s:Redraw(v:false)
endfunction

" The menu Edit, in the window and in the menu bar of macOS. what is one of
" undo, redo, cut, copy, paste, delete, all. It does what the mouse menu above
" does, for the mode Vim is in now. Cut, copy and delete need a selection and
" do nothing without one (the menu shows them grey). Called by VimFrame.
function! VimframeEdit(what) abort
  let mode = mode()
  " Waiting for an answer (hit-enter prompt, confirm) or in a terminal window:
  " the keys would get in the way.
  if mode =~# '^[rt!]'
    return
  endif
  let selecting = mode =~# "^[vVsS\<C-V>\<C-S>]"
  if a:what ==# 'undo' || a:what ==# 'redo'
    let key = a:what ==# 'undo' ? 'u' : "\<C-R>"
    if mode ==# 'c'
      return
    elseif mode =~# '^[iR]'
      " One command from Insert mode: the mode stays.
      call feedkeys("\<C-O>" . key, 'n')
    else
      " Out of Visual mode first, there "u" would make lower case. Not typed
      " ahead: that would show only with the next key (see s:InsertPaste).
      " Redraw by a timer, as s:Redraw says.
      execute 'normal! ' . (selecting ? "\<Esc>" : '') . key
      call s:Redraw(v:false)
    endif
  elseif a:what ==# 'paste'
    if selecting
      call s:PopupSelection('paste')
    elseif mode =~# '^[iR]'
      call s:InsertPaste()
    else
      call s:PopupPaste()
    endif
  elseif a:what ==# 'all'
    if selecting
      call s:PopupSelection('all')
    else
      call s:PopupAll()
    endif
  elseif selecting && index(['cut', 'copy', 'delete'], a:what) >= 0
    call s:PopupSelection(a:what)
  endif
endfunction

" 'mousemodel' as the vimrc left it. Needed to go back when "Mouse as in Neovim"
" is switched off. If the vimrc did not change it, Vim's own default applies.
let s:mousemodel_own = ''
" Whether the mouse is as in Neovim now. Only a change is applied, so another
" choice from the menu leaves a 'mousemodel' of the vimrc alone.
let s:mouse_neovim = v:true

" The mouse as in Neovim, on or off (s:view.neovimMouse, on unless false).
" At the start VimFrame has set 'mousemodel' already when it is on, so only the
" menu is switched on; later the choice from the menu switches 'mousemodel' too.
function! s:Mouse(start) abort
  " Neovim has this mouse and a menu "PopUp" of its own. The setting is for Vim
  " only, but the window shows its menu in place of Neovim's, unless the
  " settings ask for Neovim's (rightMenu "editor"). That is done once, at the
  " start: Neovim's menu cannot be got back without a restart. It goes away with
  " everything in it, also entries that init.lua made, and only if the right
  " button opens a menu at all ('mousemodel' "popup" or "popup_setpos").
  if s:nvim
    if a:start && get(s:view, 'rightMenu', '') !=# 'editor' && &mousemodel =~# '^popup'
      silent! aunmenu PopUp
      let s:gui_menu = v:true
      call s:MapRightClick()
    endif
    return
  endif
  let on = get(s:view, 'neovimMouse', v:true) ? v:true : v:false
  if a:start
    let s:mousemodel_own = &mousemodel
  elseif on == s:mouse_neovim
    return
  elseif on
    silent! set mousemodel=popup_setpos
  elseif s:mousemodel_own ==# 'popup_setpos'
    silent! set mousemodel&
  else
    execute 'silent! set mousemodel=' . s:mousemodel_own
  endif
  let s:mouse_neovim = on
  let s:gui_menu = on && (!has('menu') || !exists('*menu_info') || empty(menu_info('PopUp')))
  if s:gui_menu
    call s:MapRightClick()
  endif
endfunction

" --- Jump to a tag with the mouse ---
"
" Ctrl+click on a word, or g and click, makes Vim jump to the tag of the word, as
" CTRL-] does. Ctrl+right click, or g and right click, jumps back. Without a tags
" file (most files) that only gives an error (E433), so the menu can switch it off
" (s:view.tagClick, on unless false). Then these four are mapped to nothing, in
" Normal, Visual, Select and Insert mode. The keys CTRL-] and CTRL-T stay. A
" mapping of the vimrc is left alone, and only what is mapped here is unmapped
" when the choice is on again.
let s:tag_keys = ['<C-LeftMouse>', 'g<LeftMouse>', '<C-RightMouse>', 'g<RightMouse>']
let s:tag_mapped = []

function! s:TagClick() abort
  if get(s:view, 'tagClick', v:true)
    for [mode, key] in s:tag_mapped
      " Still ours? The vimrc may have mapped it later.
      if get(maparg(key, mode, 0, 1), 'rhs', '') ==? '<Nop>'
        execute mode . 'unmap ' . key
      endif
    endfor
    let s:tag_mapped = []
    return
  endif
  for mode in ['n', 'x', 's', 'i']
    for key in s:tag_keys
      if empty(maparg(key, mode))
        execute mode . 'noremap <silent> ' . key . ' <Nop>'
        call add(s:tag_mapped, [mode, key])
      endif
    endfor
  endfor
endfunction

" --- Shift and click extends the selection ---
"
" A click with Shift extends the selection from the cursor (or from the start of
" the selection) to the place of the click. Vim on Windows does that itself. Vim
" on Linux and macOS cannot: for it a click with Shift is a turn of the mouse
" wheel (<S-ScrollWheelDown>), it scrolls a page. So mouse.js sends the click as
" Ctrl+Alt+click there (<M-C-LeftMouse>), and this does what Windows does: Visual
" mode from the anchor to the click. Neovim gets the same key on those systems.
" A mapping of the vimrc is left alone. Not in Insert mode.
"
" The key has to do nothing with its click itself: a real click with Ctrl would
" jump to a tag (error E433 without a tags file). The place of the click comes
" from getmousepos(). Where that does not exist (Vim before 8.2.4) the key does
" a click without modifiers (<LeftMouse>) and goes back to the anchor afterwards.
" s:shift_from is [window, anchor, kind of Visual mode].
let s:shift_from = []

function! s:ShiftClick() abort
  let click = exists('*getmousepos') ? '' : '\<LeftMouse>'
  for [mode, visual] in [['n', 0], ['x', 1]]
    if empty(maparg('<M-C-LeftMouse>', mode))
      execute mode . 'noremap <silent> <expr> <M-C-LeftMouse> <SID>ShiftStart(' . visual . ')'
            \ . ' . "' . click . ':\<C-U>call <SID>ShiftEnd()\<CR>"'
    endif
  endfor
endfunction

" Called while the key is read, still in the old mode: where the selection starts.
function! s:ShiftStart(visual) abort
  if a:visual
    let s:shift_from = [win_getid(), [0, line('v'), col('v'), 0], mode()]
  else
    let s:shift_from = [win_getid(), getpos('.'), 'v']
  endif
  return ''
endfunction

" After the click: Visual mode from the anchor to the place of the click. A click
" into another window only goes there.
function! s:ShiftEnd() abort
  if empty(s:shift_from)
    return
  endif
  let [id, anchor, kind] = s:shift_from
  let s:shift_from = []
  if exists('*getmousepos')
    let pos = getmousepos()
    if pos.winid != id
      if pos.winid > 0
        call win_gotoid(pos.winid)
      endif
      return
    endif
    if pos.line < 1
      return
    endif
    let click = [0, pos.line, pos.column, 0]
  else
    if id != win_getid()
      return
    endif
    let click = getpos('.')
  endif
  call setpos('.', anchor)
  execute 'normal! ' . kind
  call setpos('.', click)
endfunction

" --- Attributes as in gvim ---
"
" With 'termguicolors' Vim in a terminal takes the colors from "guifg" and
" "guibg", but the attributes (bold, underline, ...) from "cterm=". Vim's scheme
" "default" sets some of them only with "gui=", so gvim shows them (for example
" bold Statement and Type) and a terminal does not. Other schemes can differ in
" the same way. This copies the "gui" attributes of every group that has gui
" settings to "cterm", for every color scheme, so Vim looks like gvim. Unless the
" menu has switched it off.

" The attributes of a group, "gui" or "cterm", as a list for ":highlight cterm=".
function! s:AttrList(id, mode) abort
  let found = []
  for name in ['bold', 'italic', 'underline', 'undercurl', 'strikethrough',
        \ 'reverse', 'standout']
    if synIDattr(a:id, name, a:mode) !=# ''
      call add(found, name)
    endif
  endfor
  return empty(found) ? 'NONE' : join(found, ',')
endfunction

" Groups changed by s:GuiAttrs(): name -> [original, what was set].
let s:attrs_saved = {}

" Called when Vim may have set the highlighting anew (a color scheme, 'background',
" the start) and when the menu changes the choice. A group that still has what
" was set here goes back when the choice is off. A group that has another value
" is new: Vim has reset it.
function! s:GuiAttrs() abort
  " Neovim takes the attributes from "gui=" with 'termguicolors' by itself.
  if s:nvim
    return
  endif
  let on = get(s:view, 'guiAttrs', v:true) && &termguicolors
  if !on
    for [name, saved] in items(s:attrs_saved)
      if s:AttrList(hlID(name), 'cterm') ==# saved[1]
        silent! execute 'highlight' name 'cterm=' . saved[0]
      endif
    endfor
    let s:attrs_saved = {}
    return
  endif
  for name in getcompletion('', 'highlight')
    let id = hlID(name)
    " Links have the attributes of their target.
    if id == 0 || synIDtrans(id) != id
      continue
    endif
    let want = s:AttrList(id, 'gui')
    let now = s:AttrList(id, 'cterm')
    if want ==# 'NONE' && synIDattr(id, 'fg#', 'gui') ==# '' && synIDattr(id, 'bg#', 'gui') ==# ''
      " No gui settings at all: the group only has cterm settings.
      continue
    endif
    let saved = get(s:attrs_saved, name, [])
    let original = !empty(saved) && saved[1] ==# now ? saved[0] : now
    if want ==# now
      if has_key(s:attrs_saved, name) && original ==# want
        call remove(s:attrs_saved, name)
      endif
      continue
    endif
    silent! execute 'highlight' name 'cterm=' . want
    let s:attrs_saved[name] = [original, want]
  endfor
endfunction

" Applies a color scheme if Vim knows it. background: "dark", "light" or ""
" (unchanged). Returns 1 on success, 0 otherwise.
function! s:Apply(name, background) abort
  if index(getcompletion('', 'color'), a:name) < 0
    return 0
  endif
  try
    " g:colors_name is removed first, so that setting 'background' does not reload
    " the old scheme.
    if a:background ==# 'dark' || a:background ==# 'light'
      unlet! g:colors_name
      let &background = a:background
    endif
    " In Neovim "default" is its own scheme, which sets all its colors.
    if a:name ==# 'default' && a:background !=# '' && !s:nvim
      call s:LoadDefault()
    else
      execute 'colorscheme' a:name
    endif
  catch
    echohl ErrorMsg | echomsg 'VimFrame: ' . v:exception | echohl None
    return 0
  endtry
  return 1
endfunction

" Goes back to the colors set by the vimrc. If the vimrc chooses no scheme,
" that means Vim's own colors.
function! s:VimrcColors() abort
  if s:vimrc_colors !=# ''
    call s:Apply(s:vimrc_colors, s:vimrc_background)
    return
  endif
  unlet! g:colors_name
  let &background = s:vimrc_background
  highlight clear
  if exists('g:syntax_on')
    syntax reset
  endif
endfunction

" Color scheme from the menu, "" means: as in the vimrc. theme says from which
" list ("light" or "dark") it was chosen. The mode of Vim stays. Called by
" VimFrame. Does nothing while Vim is asking a question.
function! VimframeColors(name, theme) abort
  if mode(1)[0] ==# 'r'
    return
  endif
  if a:name ==# ''
    call s:VimrcColors()
    let [s:choice, s:choice_background] = ['', '']
  else
    " The 'background' with which the scheme looks as wanted.
    let background = get(get(s:themes, a:name, {}), a:theme, a:theme)
    if !s:Apply(a:name, background)
      return
    endif
    let [s:choice, s:choice_background] = [a:name, background]
  endif
  call s:ReportColors(v:true)
  " Without a scheme in the vimrc no ColorScheme event comes.
  call s:AdjustCursorLine()
  call s:Redraw(v:true)
endfunction

" Redraws after a choice in the menu. A :redraw directly in the function called
" through the channel would leave the cursor where drawing ended until the next
" key. After a timer Vim puts it back to its place. force: redraw everything.
function! s:Redraw(force) abort
  call timer_start(0, {-> s:RedrawNow(a:force)})
endfunction

function! s:RedrawNow(force) abort
  " Not while Vim is asking a question, the screen would lose it.
  if mode(1)[0] !=# 'r'
    execute a:force ? 'redraw!' : 'redraw'
  endif
endfunction

" --- Contrast ---
"
" The cursor is drawn by VimFrame, which gets its colors from here. The color of
" CursorLine is changed if it is hard to see or too strong. Both only with
" 'termguicolors' (VimFrame sets it before the vimrc) and unless the menu has
" switched it off.

" Contrast of the cursor line against the background (WCAG ratio, 1: the same),
" [at least, at most]. On dark backgrounds it takes more to see the line.
let s:line_light = [1.4, 2.0]
let s:line_dark = [2.1, 2.4]
" Contrast that text needs to stay readable.
let s:text_min = 4.5

let s:line_orig = []  " CursorLine as the color scheme defines it
let s:line_set = []   " CursorLine as set here, [] if unchanged

function! s:Contrasting() abort
  return get(s:view, 'contrast', v:true) && &termguicolors
endfunction

" A color of a highlight group ("fg" or "bg") as [r, g, b], [] if it has none.
function! s:Color(group, what) abort
  let color = synIDattr(synIDtrans(hlID(a:group)), a:what . '#', 'gui')
  " Some schemes give the color by name.
  if color !~# '^#'
    let color = get(get(v:, 'colornames', {}), tolower(color), '')
  endif
  if color !~# '^#\x\{6}$'
    return []
  endif
  return map([1, 3, 5], {_, i -> str2nr(strpart(color, i, 2), 16)})
endfunction

" Background and text color of Normal. Without own colors the terminal draws
" white on black.
function! s:NormalColors() abort
  let back = s:Color('Normal', 'bg')
  let text = s:Color('Normal', 'fg')
  return [empty(back) ? [0, 0, 0] : back, empty(text) ? [255, 255, 255] : text]
endfunction

function! s:Hex(color) abort
  return printf('#%02x%02x%02x', a:color[0], a:color[1], a:color[2])
endfunction

" Black or white, whichever is easier to see on color.
function! s:BlackOrWhite(color) abort
  return s:Luminance(a:color) > 0.18 ? '#000000' : '#ffffff'
endfunction

" Relative luminance, 0.0 (black) to 1.0 (white).
function! s:Luminance(color) abort
  let sum = 0.0
  for [value, weight] in [[a:color[0], 0.2126], [a:color[1], 0.7152], [a:color[2], 0.0722]]
    let part = value / 255.0
    let sum += weight * (part <= 0.04045 ? part / 12.92 : pow((part + 0.055) / 1.055, 2.4))
  endfor
  return sum
endfunction

" Contrast of two colors, 1.0 to 21.0.
function! s:Ratio(a, b) abort
  let [x, y] = [s:Luminance(a:a), s:Luminance(a:b)]
  return x > y ? (x + 0.05) / (y + 0.05) : (y + 0.05) / (x + 0.05)
endfunction

" The color percent of the way from color a to color b.
function! s:Mix(a, b, percent) abort
  return map(range(3), {_, i -> (a:a[i] * (100 - a:percent) + a:b[i] * a:percent) / 100})
endfunction

" Cursor colors the menu offers, on a light and on a dark background:
" [cursor, character under it]. All from one palette, the character in a color
" that contrasts with the cursor. Violet is the dark one on light backgrounds and
" the light one on dark backgrounds.
let s:cursor_tones = {
      \ 'red': [['#e00025', '#f7e400'], ['#e00025', '#f7e400']],
      \ 'orange': [['#ef9c00', '#300a60'], ['#ef9c00', '#300a60']],
      \ 'yellow': [['#f7e400', '#300a60'], ['#f7e400', '#300a60']],
      \ 'green': [['#00953a', '#f7e400'], ['#00953a', '#f7e400']],
      \ 'blue': [['#0869b2', '#f7e400'], ['#0869b2', '#f7e400']],
      \ 'violet': [['#4e2291', '#f7e400'], ['#a690cc', '#300a60']]}

" The colors of the cursor and of the character under it, ['', '']: the
" defaults of the terminal. With a color from the menu its tone that suits the
" background. Without one, and with contrast: the colors of text and
" background.
function! s:CursorColors() abort
  let name = get(s:view, 'cursorColor', '')
  if has_key(s:cursor_tones, name)
    let dark = &termguicolors ? s:Luminance(s:NormalColors()[0]) < 0.18
          \ : &background ==# 'dark'
    return copy(s:cursor_tones[name][dark])
  endif
  if !s:Contrasting()
    return ['', '']
  endif
  let [back, text] = s:NormalColors()
  if s:Ratio(text, back) < s:text_min
    return [s:BlackOrWhite(back), s:Hex(back)]
  endif
  return [s:Hex(text), s:Hex(back)]
endfunction

" The color for the cursor line. line: that of the color scheme, [] if none.
function! s:LineColor(back, text, line) abort
  let dark = s:Luminance(a:back) < 0.18
  let [low, high] = dark ? s:line_dark : s:line_light
  let color = empty(a:line) ? a:back : a:line
  if s:Ratio(color, a:back) < low
    " Too weak: further away from the background, lighter or darker as the
    " scheme has it. If that is not enough, the other way round.
    let lighter = s:Luminance(color) == s:Luminance(a:back)
          \ ? dark : s:Luminance(color) > s:Luminance(a:back)
    let far = lighter ? [255, 255, 255] : [0, 0, 0]
    if s:Ratio(far, a:back) < low
      let far = lighter ? [0, 0, 0] : [255, 255, 255]
    endif
    for percent in range(2, 100, 2)
      let result = s:Mix(color, far, percent)
      if s:Ratio(result, a:back) >= low
        return result
      endif
    endfor
    return far
  endif
  " Too strong, or the text is hard to read on it: closer to the background, but
  " not so close that it is too weak.
  let result = color
  for percent in range(2, 100, 2)
    if s:Ratio(result, a:back) <= high && s:Ratio(a:text, result) >= s:text_min
      break
    endif
    let next = s:Mix(color, a:back, percent)
    if s:Ratio(next, a:back) < low
      break
    endif
    let result = next
  endfor
  return result
endfunction

" Adjusts CursorLine, or takes the adjustment back. Called whenever the colors
" may have changed.
function! s:AdjustCursorLine() abort
  if !exists('*hlset')
    return
  endif
  " First back to what the color scheme defines, unless it has defined
  " CursorLine anew in the meantime.
  if !empty(s:line_set) && hlget('CursorLine') == s:line_set
    call hlset([{'name': 'CursorLine', 'cleared': v:true}])
    call hlset(s:line_orig)
  endif
  let s:line_set = []
  if !s:Contrasting()
    return
  endif
  let [back, text] = s:NormalColors()
  " With "reverse" the colors are swapped; then a color of its own replaces it.
  let reverse = synIDattr(synIDtrans(hlID('CursorLine')), 'reverse', 'gui') ==# '1'
  let line = reverse ? [] : s:Color('CursorLine', 'bg')
  let color = s:LineColor(back, text, line)
  if color == line
    return
  endif
  let s:line_orig = hlget('CursorLine')
  let command = 'highlight CursorLine guibg=' . s:Hex(color)
  if reverse
    let command .= ' gui=NONE'
  endif
  " A linked group loses the link, so keep its text color.
  let front = s:Color('CursorLine', 'fg')
  if has_key(get(s:line_orig, 0, {}), 'linksto') && !empty(front)
    let command .= ' guifg=' . s:Hex(front)
  endif
  execute command
  let s:line_set = hlget('CursorLine')
endfunction

" --- Options of Vim chosen in the menu ---
"
" The menu Settings > Vim can set these options for all files: line numbers,
" cursor line, wrapping, invisible characters, spelling, indent, search. Without
" a choice the values of the vimrc stay. :set in Vim still works and the menu
" shows the result.

" The choices that are on or off, and the options they stand for.
let s:view_names = {'number': 'number', 'relativeNumber': 'relativenumber',
      \ 'cursorLine': 'cursorline', 'wrap': 'wrap', 'invisible': 'list',
      \ 'expandTab': 'expandtab', 'hlSearch': 'hlsearch',
      \ 'ignoreCase': 'ignorecase', 'smartCase': 'smartcase'}
" All options that a choice can set. "indent" is a number for 'tabstop' and
" 'shiftwidth', "spell" is "off" or a language for 'spell' and 'spelllang'.
let s:view_options = values(s:view_names) + ['tabstop', 'shiftwidth', 'spell', 'spelllang']
let s:vimrc_view = {}    " the values the vimrc has set
let s:view_values = {}   " options set by VimFrame: option -> value
let s:view_count = 0     " counts the changes of s:view_values
" Vim remembers these options per window and buffer. So the buffers that existed
" at the last change get the values once in every window that shows them
" (w:vimframe_view: buffer -> s:view_count). Newer buffers get them from the
" global values.
let s:view_old = {}

" At VimEnter: remember what the vimrc has set, then apply the saved choice.
function! s:StartView() abort
  for option in s:view_options
    let s:vimrc_view[option] = eval('&g:' . option)
  endfor
  let s:vimrc_clipboard = &clipboard
  call s:ApplyView()
endfunction

" The options the current choice sets: option -> value.
function! s:ChosenOptions() abort
  let chosen = {}
  for [name, option] in items(s:view_names)
    if has_key(s:view, name)
      let chosen[option] = s:view[name] ? 1 : 0
    endif
  endfor
  if get(s:view, 'indent', 0) > 0
    let chosen.tabstop = s:view.indent
    let chosen.shiftwidth = s:view.indent
  endif
  let spell = get(s:view, 'spell', '')
  if spell ==# 'off'
    let chosen.spell = 0
  elseif spell !=# ''
    let chosen.spell = 1
    let chosen.spelllang = spell
  endif
  return chosen
endfunction

" The system clipboard for every yank and paste ('clipboard' has "unnamedplus"),
" if the menu says so; without a choice as the vimrc has it.
let s:vimrc_clipboard = ''
let s:clipboard_chosen = 0
function! s:ApplyClipboard() abort
  if !has('clipboard')
    return
  endif
  if has_key(s:view, 'clipboard')
    let s:clipboard_chosen = 1
    if s:view.clipboard
      set clipboard^=unnamedplus
    else
      set clipboard-=unnamedplus
    endif
  elseif s:clipboard_chosen
    " The choice is taken back: as the vimrc had it. Not touched otherwise,
    " so a :set clipboard of the user stays.
    let s:clipboard_chosen = 0
    let &clipboard = s:vimrc_clipboard
  endif
endfunction

" After the file type plugins: they may set 'shiftwidth' and the like again.
function! s:ViewFiletype() abort
  if !s:IsFile(bufnr('%'))
    return
  endif
  for [option, value] in items(s:ChosenOptions())
    execute 'let &l:' . option . ' = ' . string(value)
  endfor
endfunction

" Sets the chosen options for all files. An option whose choice is taken back
" gets the value of the vimrc again.
function! s:ApplyView() abort
  let chosen = s:ChosenOptions()
  for option in s:view_options
    if has_key(chosen, option)
      let s:view_values[option] = chosen[option]
    elseif has_key(s:view_values, option)
      let s:view_values[option] = s:vimrc_view[option]
    endif
  endfor
  call s:ApplyClipboard()
  if empty(s:view_values)
    return
  endif
  let s:view_count += 1
  " For files opened from now on.
  for [option, value] in items(s:view_values)
    execute 'let &g:' . option . ' = ' . string(value)
  endfor
  let s:view_old = {}
  for info in getbufinfo()
    let s:view_old[info.bufnr] = 1
  endfor
  " The files in windows, in all tab pages. Help and the like stay.
  for window in getwininfo()
    if s:IsFile(window.bufnr)
      for [option, value] in items(s:view_values)
        call settabwinvar(window.tabnr, window.winnr, '&' . option, value)
      endfor
      let seen = gettabwinvar(window.tabnr, window.winnr, 'vimframe_view', {})
      let seen[window.bufnr] = s:view_count
      call settabwinvar(window.tabnr, window.winnr, 'vimframe_view', seen)
    endif
  endfor
endfunction

" A buffer is entered (autocommand BufEnter): gives it the values, if this
" window has not had them since the last change. So a later :set stays.
function! s:ViewShown(nr) abort
  if !has_key(s:view_old, a:nr) || a:nr != bufnr('%') || !s:IsFile(a:nr)
    return
  endif
  if !exists('w:vimframe_view')
    let w:vimframe_view = {}
  endif
  if get(w:vimframe_view, a:nr) != s:view_count
    let w:vimframe_view[a:nr] = s:view_count
    for [option, value] in items(s:view_values)
      execute 'let &l:' . option . ' = ' . string(value)
    endfor
  endif
endfunction

" A new window takes over the options of the previous one (autocommand WinNew),
" so also what that one has had.
function! s:ViewSplit() abort
  let w:vimframe_view = copy(getwinvar(winnr('#'), 'vimframe_view', {}))
endfunction

" A new choice from the menu. Called by VimFrame.
function! VimframeView(view) abort
  let s:view = a:view
  call s:ApplyView()
  call s:GuiAttrs()
  call s:Mouse(v:false)
  call s:TagClick()
  call s:AdjustCursorLine()
  call s:Redraw(v:false)
  if mode(1)[0] !=# 'r'
    call s:Report(s:Status())
  endif
endfunction

" --- Commands ---
"
" VimFrame calls the Vimframe...() functions through the channel. Most of the
" commands below only store their arguments and then type one of the <Plug>
" mappings, as if from Normal mode. So Vim can ask its usual questions
" (unsaved changes, swap file).
"
" Types the mapping keys from Normal mode, whatever mode Vim is in. Does
" nothing while Vim is waiting for an answer, the keys would get in the way.
function! s:FromNormalMode(keys) abort
  if mode(1)[0] ==# 'r'
    return
  endif
  call s:Busy()
  call feedkeys("\<C-\>\<C-N>", 'n')
  call feedkeys(a:keys, 'm')
endfunction

" Opens a file. Called by VimFrame (file tree, Open File).
function! VimframeOpen(path) abort
  let s:pending = fnamemodify(a:path, ':p')
  call s:FromNormalMode("\<Plug>(vimframe-open)")
endfunction

" Creates a new, empty file. Called by VimFrame.
function! VimframeNew() abort
  call s:FromNormalMode("\<Plug>(vimframe-new)")
endfunction

" Opens the vimrc (also if it does not exist yet: it is created when saved).
" Called by VimFrame.
function! VimframeVimrc() abort
  if s:nvim
    " Neovim: its init file; init.lua in the config folder if there is none yet.
    let path = $MYVIMRC !=# '' ? $MYVIMRC : stdpath('config') . '/init.lua'
  else
    let path = $MYVIMRC !=# '' ? $MYVIMRC
          \ : has('win32') ? expand('~/vimfiles/vimrc') : expand('~/.vimrc')
  endif
  call VimframeOpen(path)
endfunction

" Saves the active file. Called by VimFrame.
function! VimframeSave() abort
  call s:FromNormalMode("\<Plug>(vimframe-save)")
endfunction

" Saves under a new name: asks VimFrame for the dialog. Called by VimFrame.
function! VimframeSaveAs() abort
  call s:FromNormalMode("\<Plug>(vimframe-save-as)")
endfunction

" The answer from that dialog: save buffer nr as path. Called by VimFrame.
function! VimframeWrite(nr, path) abort
  let s:target = a:nr
  let s:pending = a:path
  call s:FromNormalMode("\<Plug>(vimframe-write)")
endfunction

" Turns the active file into an HTML page in the folder dir. Called by VimFrame.
function! VimframeHtml(dir) abort
  let s:pending = a:dir
  call s:FromNormalMode("\<Plug>(vimframe-html)")
endfunction

" Shows an open file. Called by VimFrame (click on a tab).
function! VimframeShow(nr) abort
  let s:target = a:nr
  call s:FromNormalMode("\<Plug>(vimframe-show)")
endfunction

" Closes an open file. Called by VimFrame (x on a tab).
function! VimframeClose(nr) abort
  let s:target = a:nr
  call s:FromNormalMode("\<Plug>(vimframe-close)")
endfunction

" Closes all open files but one. Called by VimFrame (menu of a tab).
function! VimframeCloseOthers(nr) abort
  let s:target = a:nr
  call s:FromNormalMode("\<Plug>(vimframe-close-others)")
endfunction

" Puts the cursor into line lnum of the file nr, if Vim shows that file. Called
" by VimFrame (double click in the reading view).
function! VimframeGoTo(nr, lnum) abort
  let s:target = a:nr
  let s:line = a:lnum
  call s:FromNormalMode("\<Plug>(vimframe-goto)")
endfunction

" Another folder: close all files, then change there. Called by VimFrame.
function! VimframeFolder(path) abort
  call s:LeaveFolder(a:path, a:path)
endfunction

" Close the folder: close all files, then change to the home folder, so nothing
" stays in the old one. Called by VimFrame.
function! VimframeCloseFolder(home) abort
  call s:LeaveFolder(a:home, '')
endfunction

" dir is where Vim shall go ("": stay), name what is reported then ("": no
" folder is open).
function! s:LeaveFolder(dir, name) abort
  if mode(1)[0] ==# 'r'
    return
  endif
  let s:folder = {'dir': a:dir, 'name': a:name}
  call s:FromNormalMode("\<Plug>(vimframe-folder)")
endfunction

" The mappings used by s:FromNormalMode. <Plug> mappings cannot be typed on
" the keyboard, so they take no key away from the user.
nnoremap <silent> <Plug>(vimframe-restore) :<C-U>execute <SID>Restore()<CR>
nnoremap <silent> <Plug>(vimframe-folder) :<C-U>call <SID>Folder()<CR>
nnoremap <silent> <Plug>(vimframe-open) :<C-U>call <SID>Edit()<CR>
nnoremap <silent> <Plug>(vimframe-show) :<C-U>call <SID>Show()<CR>
nnoremap <silent> <Plug>(vimframe-close) :<C-U>call <SID>Close()<CR>
nnoremap <silent> <Plug>(vimframe-close-others) :<C-U>call <SID>CloseOthers()<CR>
nnoremap <silent> <Plug>(vimframe-goto) :<C-U>call <SID>GoTo()<CR>
nnoremap <silent> <Plug>(vimframe-new) :<C-U>call <SID>New()<CR>
nnoremap <silent> <Plug>(vimframe-save) :<C-U>call <SID>Save()<CR>
nnoremap <silent> <Plug>(vimframe-save-as) :<C-U>call <SID>SaveAs()<CR>
nnoremap <silent> <Plug>(vimframe-write) :<C-U>call <SID>Write()<CR>
nnoremap <silent> <Plug>(vimframe-html) :<C-U>call <SID>Html()<CR>

" The work of VimframeOpen. The path is in s:pending.
function! s:Edit() abort
  " If the file is already visible in a window, go there. (Another :edit would
  " load it again.)
  for nr in range(1, winnr('$'))
    let name = fnamemodify(bufname(winbufnr(nr)), ':p')
    if has('win32') ? name ==? s:pending : name ==# s:pending
      execute nr . 'wincmd w'
      return
    endif
  endfor

  call s:UseNormalWindow()
  " confirm: Vim asks instead of giving up because of changes.
  call s:Run('confirm edit ' . fnameescape(s:pending))
endfunction

" The work of VimframeNew.
function! s:New() abort
  call s:UseNormalWindow()
  " Without 'hidden' Vim asks about changes as usual.
  call s:Run('confirm enew')
endfunction

" The work of VimframeSave.
function! s:Save() abort
  " Without a name Vim cannot write: then ask for one.
  if &buftype ==# '' && bufname('%') ==# ''
    call s:SaveAs()
  else
    " update writes only if there are changes, confirm asks e.g. for "readonly".
    call s:Run('confirm update')
  endif
endfunction

" Asks VimFrame for the "Save As" dialog ("saveas"), the console version of
" Vim has none. VimFrame answers with VimframeWrite().
function! s:SaveAs() abort
  call s:UseNormalWindow()
  call s:Send({'event': 'saveas', 'nr': bufnr('%'),
        \ 'dir': bufname('%') ==# '' ? getcwd() : expand('%:p:h'),
        \ 'name': expand('%:t')})
endfunction

" The work of VimframeWrite: buffer s:target, name s:pending.
function! s:Write() abort
  " If Vim shows something else by now, write nothing.
  if bufnr('%') != s:target
    return
  endif
  let unnamed = bufname('%') ==# ''
  let last = bufnr('$')
  " confirm: Vim asks before overwriting another file.
  call s:Run('confirm saveas ' . fnameescape(s:pending))
  " :saveas keeps the old name as a buffer of its own. If there was no name, an
  " empty tab would be left over.
  if unnamed
    for nr in range(last + 1, bufnr('$'))
      if bufexists(nr) && bufname(nr) ==# '' && !bufloaded(nr)
        execute 'bwipeout' nr
      endif
    endfor
  endif
  " For the file tree: a file may have been added.
  call s:Send({'event': 'written'})
endfunction

" For the file tree: files may have been added or removed. Vim has saved a file
" or run a shell command (":!").
function! s:TreeChanged() abort
  if exists('s:channel') && s:IsOpen()
    call s:Send({'event': 'written'})
  endif
endfunction

" The work of VimframeHtml. The folder is in s:pending.
function! s:Html() abort
  call s:UseNormalWindow()
  call s:Run('call s:MakeHtml()')
endfunction

" Neovim has :TOhtml in an optional package that is not loaded at the start.
" Its plugin does nothing when g:loaded_2html_plugin is set, so that goes first.
" If 'packpath' does not lead to the package, its folder in the runtime is added.
function! s:LoadNvimTohtml() abort
  silent! unlet g:loaded_2html_plugin
  silent! packadd nvim.tohtml
  if exists(':TOhtml')
    return
  endif
  let dir = $VIMRUNTIME . '/pack/dist/opt/nvim.tohtml'
  if isdirectory(dir)
    let &runtimepath .= ',' . escape(dir, ',')
    silent! runtime plugin/tohtml.lua
  endif
endfunction

" Converts the active file with :TOhtml, as Vim shows it: the colors of the
" window, line numbers if they are on, changes that are not saved. The page is
" written to <folder>/<key>/<name>.html (the key keeps files of the same name
" apart) and VimFrame is told ("html"). The window stays as it was.
function! s:MakeHtml() abort
  if &buftype !=# ''
    throw 'Vim:' . (s:german ? 'Diese Ansicht kann nicht als HTML gezeigt werden'
          \ : 'This window cannot be shown as HTML')
  endif
  if !exists(':TOhtml')
    if s:nvim
      call s:LoadNvimTohtml()
    else
      runtime plugin/tohtml.vim
    endif
  endif
  if !exists(':TOhtml')
    throw 'Vim:' . (s:german ? ':TOhtml fehlt in diesem Vim' : ':TOhtml is missing in this Vim')
  endif
  let path = expand('%:p') !=# '' ? expand('%:p') : 'untitled'
  " Only characters that can be in an address and in a file name on every system.
  let name = substitute(expand('%:t') !=# '' ? expand('%:t') : 'untitled',
        \ '[\\/:*?"<>|#%[:cntrl:]]', '_', 'g')
  let name = substitute(name, '^\.', '_', '')
  let dir = s:pending . '/' . strpart(sha256(path), 0, 10)
  let out = dir . '/' . name . '.html'
  call mkdir(dir, 'p')

  " No script (no line ids), no folds, long lines wrap, no progress bar.
  let wanted = {'html_line_ids': 0, 'html_ignore_folding': 1,
        \ 'html_pre_wrap': 1, 'html_no_progress': 1}
  let saved = {}
  let source = bufnr('%')
  let window = win_getid()
  let page = -1
  try
    for [key, value] in items(wanted)
      let saved[key] = get(g:, key, v:null)
      let g:[key] = value
    endfor
    if s:nvim
      " The command :TOhtml of Neovim does not pass the option for line
      " numbers on, so the converter is called directly.
      let lines = luaeval("require('tohtml').tohtml(0, {number_lines = _A})",
            \ &number || &relativenumber ? v:true : v:false)
    else
      TOhtml
      let page = bufnr('%')
      if page == source
        throw 'Vim:TOhtml'
      endif
      let lines = getline(1, '$')
    endif
    " The page is UTF-8 whatever Vim uses inside; the address bar and the
    " title show the name of the file, not its folder.
    if &encoding !=# 'utf-8'
      call map(lines, {_, line -> iconv(line, &encoding, 'utf-8')})
    endif
    let dark = &termguicolors ? s:Luminance(s:NormalColors()[0]) < 0.18
          \ : &background ==# 'dark'
    let shown = substitute(substitute(substitute(name, '&', '\&amp;', 'g'), '<', '\&lt;', 'g'), '>', '\&gt;', 'g')
    for i in range(min([len(lines), 40]))
      let lines[i] = substitute(lines[i], '^<meta charset="[^"]*">', '<meta charset="UTF-8">', '')
      let lines[i] = substitute(lines[i], '^<title>.*</title>$', '<title>' . escape(shown, '\&~') . '</title>', '')
      " For the printer: black on white. Colors made for a dark background are
      " hard to read on paper, so then the syntax goes black too (bold and
      " underline stay); with a light scheme the colors stay.
      if lines[i] ==# '</style>'
        let lines[i] = '</style>' . "\n" . '<style>@media print { body, pre { color: #000000; background-color: #ffffff; }'
              \ . (dark ? ' span { color: #000000 !important; }' : '') . ' }</style>'
      endif
    endfor
    call writefile(split(join(lines, "\n"), "\n", 1), out)
  finally
    for [key, value] in items(saved)
      if value is v:null
        silent! unlet g:[key]
      else
        let g:[key] = value
      endif
    endfor
    if page > 0 && page != source && bufexists(page)
      execute 'silent! bwipeout!' page
    endif
    call win_gotoid(window)
  endtry
  call s:Send({'event': 'html', 'name': out})
endfunction

" Runs a command during which Vim may ask a question. Shows an error as Vim
" would. The redraw afterwards avoids that Vim waits for ENTER after a
" question.
function! s:Run(command) abort
  try
    execute a:command
    redraw
  " E37, E516: cancelled in the question, no error message needed.
  catch /:E\%(37\|516\):/
    redraw
  catch /^Vim/
    " VimFrame shall show the message, so it leaves the reading view. Not after
    " "Abort" in a question, then nothing has happened.
    let s:failed = v:exception !=# 'Vim:Interrupt'
    echohl ErrorMsg
    echomsg substitute(v:exception, '^Vim\%((\a\+)\)\=:', '', '')
    echohl None
  endtry
endfunction

" Makes sure the current window is a normal one: files are not opened in help,
" terminal or quickfix windows.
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

" The work of VimframeShow.
function! s:Show() abort
  if !buflisted(s:target) || bufnr('%') == s:target
    return
  endif
  " Already visible in a window: go there.
  if bufwinnr(s:target) > 0
    execute bufwinnr(s:target) . 'wincmd w'
    return
  endif
  call s:UseNormalWindow()
  " Without 'hidden' Vim asks about changes here as usual.
  call s:Run('confirm buffer ' . s:target)
endfunction

" The work of VimframeGoTo. zv opens folds, zz puts the line in the middle.
function! s:GoTo() abort
  if bufnr('%') == s:target
    call cursor(min([s:line, line('$')]), 1)
    normal! zvzz
  endif
endfunction

" The work of VimframeClose: like :bdelete, but the windows stay and show
" another file.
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
  " The replacement is the right neighbour in the tabs, otherwise the left one,
  " or the file that shall stay (s:keep, see s:CloseOthers).
  let right = filter(copy(others), {_, n -> n > nr})
  let other = empty(right) ? others[-1] : right[0]
  if index(others, s:keep) >= 0
    let other = s:keep
  endif

  " If Vim is about to ask about changes, the file shall be visible then.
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
  " Cancelled: show everything as before.
  if buflisted(nr)
    for id in windows
      call win_execute(id, 'hide buffer ' . nr)
    endfor
  elseif before && buflisted(before)
    execute 'hide buffer' before
  endif
endfunction

" The file that stays while the others are closed (s:CloseOthers), or 0.
let s:keep = 0

" The work of VimframeCloseOthers: the file s:target stays and is shown, all
" others are closed, the modified ones first. If a question is cancelled, that
" file and the ones after it stay open.
function! s:CloseOthers() abort
  let keep = s:target
  if !buflisted(keep)
    return
  endif
  call s:Show()
  if bufnr('%') != keep
    return
  endif
  let s:keep = keep
  try
    for file in sort(filter(s:FileBuffers(), {_, b -> b.bufnr != keep}),
          \ {a, b -> b.changed - a.changed})
      let s:target = file.bufnr
      call s:Close()
      if buflisted(file.bufnr) && getbufvar(file.bufnr, '&modified')
        break
      endif
    endfor
  finally
    let s:keep = 0
    let s:target = keep
  endtry
endfunction

" The work of VimframeFolder and VimframeCloseFolder. If a question is cancelled,
" everything stays in the old folder.
function! s:Folder() abort
  " During a question the next call may already arrive.
  let folder = s:folder
  if !s:CloseAll()
    return
  endif
  if folder.dir !=# ''
    call VimframeCd(folder.dir)
  endif
  call s:Send({'event': 'folder', 'name': folder.name})
endfunction

" Closes all files, the modified ones first: if that is cancelled for one of
" them, the others stay open. Returns 0 if cancelled.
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

" Changes the working folder. Called by VimFrame and by s:Folder.
function! VimframeCd(path) abort
  execute 'cd' fnameescape(a:path)
endfunction

" --- Start ---
call s:Connect($VIMFRAME_ADDR, $VIMFRAME_TOKEN)

" Programs started from Vim shall not see the token.
unlet $VIMFRAME_ADDR $VIMFRAME_TOKEN $VIMFRAME_SCRIPT
unlet $VIMFRAME_COLORS $VIMFRAME_BACKGROUND $VIMFRAME_THEMES $VIMFRAME_LANG
unlet $VIMFRAME_VIEW
unlet! $VIMFRAME_RESTORE

let &cpo = s:cpo_save
unlet s:cpo_save
