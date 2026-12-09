; Install the bundled CLI and skill source, and register the default
; %LOCALAPPDATA%\Weeco\bin shim directory on the current user's PATH, before
; the App is launched. The fallback headless mode covers a CLI install that
; failed after PATH was still worth setting; the App's first run repeats the
; same idempotent install for portable packages and updates.
!macro customInstall
  nsExec::ExecToLog '"$INSTDIR\cli\weeco\weeco.exe" install'
  Pop $0
  StrCmp $0 "0" weeco_path_done
    nsExec::ExecToLog '"$INSTDIR\Weeco.exe" --register-path'
    Pop $0
  weeco_path_done:
!macroend
