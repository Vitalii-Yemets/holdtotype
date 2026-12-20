package main

func init() {
	msgs["de"] = map[string]string{
		"menu.sub.start": "Untertitel starten",
		"menu.sub.stop": "Untertitel beenden",
		"sub.title": "Untertitel",
		"sub.title.tr": "Übersetzung",
		"sub.follow": "zum Neuesten ↓",
		"sub.loading": "Modell wird geladen…",
		"sub.listening": "Höre auf den Ton des Computers…",
		"sub.listening.apps": "Höre auf die gewählten Programme…",
		"sub.waiting": "Warte auf Ton der gewählten Programme…",
		"sub.restarting": "Die Erkennung startet neu…",
		"sub.err.nomodel": "Untertitel: für ihre Sprache ist kein Modell installiert",
		"sub.err.engine": "Untertitel: die Erkennungs-Engine startete nicht",
		"sub.err.device": "Untertitel: kein Wiedergabegerät zum Mithören",
		"sub.err.lost": "Untertitel beendet: die Erkennungs-Engine fiel immer wieder aus",
		"app.name": "{app}", "already.running": "Die Anwendung läuft bereits (Tray-Symbol).",
		"err.title": "{app} — Fehler", "cfg.err.title": "{app} — Konfigurationsfehler",
		"err.details": "\n\nDetails in {log}", "err.hook": "Tastatur-Hook fehlgeschlagen: %s",
		"err.mic": "Mikrofon: %s", "err.hotkey.cfg": "Tastenkürzel in config.json: %s",
		"err.model.notfound": "Modelldatei nicht gefunden: %s\nProjekt neu bauen (.\\build.ps1) oder \"model\" in config.json korrigieren",
		"err.server.repeat":  "whisper-server stürzt wiederholt ab — siehe {log}",
		"err.server.dead":    "Erkennungsserver %s antwortet nicht (server_url/server_autostart in config.json)",
		"err.server.timeout": "whisper-server antwortete nicht innerhalb von %s",
		"err.server.start":   "whisper-server beim Start beendet (siehe Log)",
		"err.srv.noaddr":    "der externe Erkennungsserver ist nicht eingerichtet — Adresse in den Einstellungen setzen",
		"err.webview":        "Das Einstellungsfenster benötigt die Microsoft WebView2 Runtime (in Windows 11 enthalten).\nInstallieren Sie sie oder bearbeiten Sie config.json manuell.",
		"status.loading":     "Modell wird geladen…", "status.ready": "Bereit — %s halten und sprechen",
		"status.recording": "Aufnahme läuft…", "status.transcribing": "Erkenne…", "status.disabled": "Deaktiviert",
		"status.server.restart": "Erkennungsserver abgestürzt, Neustart…", "status.cfg.err": "Fehler in config.json (siehe Log)",
		"menu.settings": "Einstellungen…", "menu.enable": "Aktivieren", "menu.disable": "Deaktivieren",
		"menu.open.config": "config.json öffnen", "menu.open.log": "Log öffnen",
		"menu.about": "Über", "menu.quit": "Beenden",
		"err.port.busy": "Port %d ist belegt: ein anderes Programm hört darauf. Ändern Sie den Port in den Einstellungen.",
		"ov.speak": "Sprechen…", "ov.transcribing": "Erkenne", "ov.asking": "Warte auf Ihre Antwort", "ov.inserted": "Eingefügt: %d Zeichen", "ov.left": "noch %d s", "ov.esc": "1…9 · Enter · Esc bricht ab", "err.net.dns": "Keine Verbindung zu %s — Internet prüfen", "err.net.timeout": "Der Server hat nicht rechtzeitig geantwortet — erneut versuchen", "err.net.down": "Verbindung nicht möglich — Internet prüfen", "err.net.cert": "Die Verbindung ist nicht sicher — Datum und Virenschutz prüfen", "err.answer": "Der Server antwortete unverständlich — später versuchen", "err.file.missing": "Datei nicht gefunden", "err.file.denied": "Kein Zugriff auf die Datei — das Programm schließen, das sie hält", "err.disk.full": "Kein Speicherplatz auf der Festplatte", "err.cancelled": "Abgebrochen", "err.generic": "Hat nicht geklappt — Einzelheiten im Protokoll", "err.server.launch": "%s konnte nicht gestartet werden — Serverpfad unter System prüfen",
		"ov.err.recognize": "Erkennungsfehler (siehe Log)", "ov.err.paste": "Nicht eingefügt — der Text steht im letzten Ergebnis",
		"ov.moved":  "Das Fenster hat gewechselt — der Text liegt in der Zwischenablage",
		"copy.ok":   "Kopiert",
		"copy.none": "Nichts zu kopieren",
		"copy.fail": "Kopieren fehlgeschlagen: %s",
		"mic.busy":  "Ein Diktat läuft, jetzt geht das nicht", "mic.check.ok": "Klingt gut: Spitze %.0f dB, Sprache in %.0f%% der Aufnahme",
		"mic.check.quiet": "Zu leise: Spitze %.0f dB — Mikrofonpegel in Windows anheben oder näher sitzen", "mic.check.clipped": "Übersteuert: %.1f%% der Abtastwerte abgeschnitten — Mikrofonpegel senken", "mic.check.silent": "Keine Sprache gehört — prüfen Sie, ob das richtige Mikrofon gewählt und nicht stumm ist",
		"ov.quiet": "Zu leise, es war fast nichts zu hören", "ov.clipped": "Übersteuert — der Ton wurde abgeschnitten",
		"ov.cmd.cancelled": "Per Sprache abgebrochen",
		"ov.undo.done": "Gelöscht: %d Zeichen", "ov.undo.none": "Nichts zu löschen", "ov.undo.typed": "Nicht gelöscht: seitdem wurde getippt oder geklickt",
		"ov.undo.window": "Nicht gelöscht: ein anderes Fenster", "ov.undo.sent": "Nicht gelöscht: schon mit Enter gesendet", "ov.undo.old": "Nicht gelöscht: die Einfügung ist zu alt",
		"ov.undo.breaks": "Nicht gelöscht: der Text hatte Zeilenumbrüche", "ov.undo.long": "Nicht gelöscht: der Text ist zu lang", "ov.undo.moved": "Löschen abgebrochen: das Fenster hat gewechselt",
		"ov.shape.next": "Nächste Phrase: %s", "cmd.heading": "Überschrift", "cmd.list": "Liste", "cmd.capital": "großgeschrieben", "cmd.quotes": "in Anführungszeichen", "cmd.nostop": "ohne Punkt",
		"ov.silence":       "Stille — nichts erkannt", "ov.server.loading": "Server lädt noch",
		"ov.stop.silence":  "Bei Stille beendet",
		"ov.tooshort":  "Zu kurz — Tasten länger halten",
		"ov.cancelled": "Abgebrochen", "ov.editing": "Bearbeite: %s", "ov.translating": "Übersetze",
		"ov.llm.needed": "Diese Sprache benötigt das LLM-Modul", "td.title": "Übersetzen nach:", "td.plain": "In die Ausgangssprache übersetzen",
		"cap.title": "{app} — Tastenkürzel", "cap.prompt": "Neue Tastenkombination drücken\n\njetzt: %s   ·   Esc — Abbrechen",
		"cap.selected": "Gewählt: %s", "cap.cancelled": "Abgebrochen", "hk.taken": "%s ist von Windows belegt: %s. Das Diktat startet womöglich nie", "hk.lock": "Computer sperren", "hk.desktop": "Desktop anzeigen", "hk.explorer": "Explorer", "hk.run": "Ausführen-Fenster", "hk.settings": "Windows-Einstellungen", "hk.search": "Suche", "hk.center": "Infocenter", "hk.menu": "Power-User-Menü", "hk.clipboard": "Zwischenablageverlauf", "hk.gamebar": "Gamebar", "hk.voice": "Windows-Spracheingabe", "hk.project": "Projizieren", "hk.tasks": "Taskansicht", "hk.layout": "Tastaturlayout wechseln", "hk.newdesktop": "neuer Desktop", "hk.closedesktop": "Desktop schließen", "hk.snip": "Screenshot-Werkzeug", "hk.switch": "Fenster wechseln", "hk.close": "Fenster schließen", "hk.cycle": "Fenster durchblättern", "hk.start": "Startmenü", "hk.taskmgr": "Task-Manager", "hk.secure": "Sicherheitsbildschirm",
		"model.switching": "Modellwechsel — der Erkenner startet neu…", "model.del.active": "Aktives Modell kann nicht gelöscht werden",
		"model.del.ok":   "Modell gelöscht",
		"pack.del.ok": "Sprachpaket gelöscht",
		"pack.kept": "Das Paar ist aus der Liste entfernt, sein Paket bleibt: ein anderes Paar braucht es",
		"about.text":     "{app} %s\n\nSprache → Text an der Cursorposition.\nCursor in ein Eingabefeld setzen, %s halten, sprechen, loslassen — der Text wird eingefügt.\n\nErkennung: whisper.cpp, vollständig lokal und offline.\nModell: %s (Sprache: %s)\n\nEinstellungen: Klick auf das Tray-Symbol oder config.json.\nLogs: {log} (max. ~2 MB).",
		"status.nomodel": "Kein Erkennungsmodell geladen — wählen Sie eines in den Einstellungen",
		"tf.title": "%s übersetzt nicht. Trotzdem übersetzen?",
		"tf.yes": "Ja, über %s",
		"tf.no": "Wie erkannt",
		"hk.lone": "%s ist eine einzelne Taste: solange sie das Kürzel ist, lässt sie sich nicht mehr normal tippen",
		"snd.ok": "Pegel in Ordnung",
		"snd.quiet": "leise — sprechen Sie näher am Mikrofon",
		"snd.clipped": "zu laut, der Ton übersteuert",
		"snd.silent": "Stille in der Aufnahme",
		"status.parked": "Modelle entladen — das nächste Diktat lädt sie neu",
		"status.nomodel.lang": "Für %s ist das Modell %s nicht installiert — öffnen Sie „Sprachen“",
		"menu.lastcopy":  "Letztes Ergebnis kopieren",
		"ov.copied":      "In die Zwischenablage kopiert", "ov.kept": "Abgebrochen — Text bleibt im letzten Ergebnis",
		"ov.llm.skipped": "Eingefügt ohne das Profil „%s“",
		"fd.title":       "Fokus gewechselt — einfügen?", "fd.here": "Hier einfügen", "fd.copy": "Kopieren",
		"fd.keep":            "Behalten",
		"ov.err.mic":         "Mikrofon nicht verfügbar — prüfen Sie das Gerät in den Einstellungen",
		"ov.notranslate":     "Das aktive Modell kann nicht übersetzen — wie erkannt eingefügt",
		"ov.engine.fallback": "Die andere Engine startete nicht — es bleibt bei der aktuellen",
		"route.speech":       "Sprache auf %s", "route.other": "Andere Sprachen", "route.translate": "Übersetzung",
		"route.lang.auto":    "beliebige Sprache",
		"route.why.language": "hier genauer, mit Satzzeichen", "route.why.otherlang": "99 Sprachen",
		"route.why.translate": "nur Whisper übersetzt", "route.why.notinstalled": "das russische Modell ist nicht installiert",
		"route.why.unknownlang": "keine Sprache gesetzt — nur Whisper erkennt sie", "route.why.forced": "in config.json erzwungen",
		"status.line": "Bereit · %s · %.1f GB frei", "state.ram.free": "%d MB frei",
		"ago.now": "gerade eben", "ago.min": "vor %d Min.", "ago.hour": "vor %d Std.",
		"chars": "%d Zeichen", "inserted.into": "eingefügt in %s",
		"punct.prompt":         "Setze Satzzeichen und Großschreibung. Ändere die Wörter nicht, übersetze nicht, füge nichts hinzu. Gib nur den korrigierten Text zurück.",
		"err.sherpa.notfound":  "sherpa-Erkennung nicht gefunden: %s",
		"err.sherpa.start":     "sherpa-server hat sich beim Start beendet (siehe Protokoll)",
		"err.sherpa.translate": "dieses Modell kann nicht übersetzen",
		"err.sherpa.model":     "Modelldatei nicht gefunden: %s — laden Sie sie in den Einstellungen oder korrigieren Sie sherpa_model in config.json",
		"err.hotkey.dup":       "Das Kürzel „%s“ ist doppelt vergeben — Kürzel müssen eindeutig sein",
		"cfg.err.recovered":    "config.json ist beschädigt (%s).\nDie Datei wurde als %s gesichert, die Einstellungen wurden zurückgesetzt.",
		"err.disk.space":       "wenig Speicherplatz: %d MB frei, ~%d MB nötig",
		"err.model.dir":       "der Ordner %s konnte nicht angelegt werden — prüfen Sie den Zugriff",
		"err.save":             "Einstellungen nicht gespeichert: %s — die alten bleiben",
		"err.port":             "Port %d passt nicht: eine Nummer zwischen 1024 und 65535 wählen",
		"err.nolangs":          "lassen Sie mindestens eine Sprache für die Übersetzungsfrage stehen",
		"ov.mic.lost":          "Mikrofon weg — Aufnahme abgebrochen",
		"err.hash":             "die heruntergeladene Datei ist beschädigt — bitte erneut versuchen",
		"models.check.ok":      "Geprüfte Modelle: %d — alle Dateien in Ordnung",
		"models.check.none":    "Nichts zu prüfen — kein installiertes Modell hat einen Referenz-Hash",
		"models.check.bad":     "Beschädigte Dateien: %s — Modell erneut herunterladen",
		"hist.insert.gone":     "Eintrag nicht gefunden",
		"ov.aim": "Klicken Sie das Feld zum Einfügen an · Esc bricht ab",
		"hist.aim.armed": "klicken Sie das Feld zum Einfügen an",
		"hist.aim.busy": "warte bereits auf einen Klick",
		"hist.aim.off": "Einfügen abgebrochen",
		"hist.insert.nowin":    "kein Ziel zum Einfügen — der Text liegt in der Zwischenablage",
		"hist.insert.ok":       "in „%s“ eingefügt",
		"lists.bad":            "diese Datei passt nicht",
		"lists.saved":          "gespeichert in %s",
		"lists.added":          "hinzugefügt: %d, übersprungen: %d",
		"lists.save.title":     "Wohin die Listen speichern",
		"lists.open.title":     "Welche Datei laden",
		"un.title":             "{app} — Deinstallation", "un.confirm": "{app} von diesem Rechner entfernen?",
		"un.data": "Auch Einstellungen, geladene Modelle und Untertitel-Mitschriften löschen?", "un.done": "{app} wurde entfernt.",
		"srv.restarting": "Erkennung wird mit den neuen Einstellungen neu gestartet…",
	}
	msgs["fr"] = map[string]string{
		"menu.sub.start": "Démarrer les sous-titres",
		"menu.sub.stop": "Arrêter les sous-titres",
		"sub.title": "Sous-titres",
		"sub.title.tr": "Traduction",
		"sub.follow": "au plus récent ↓",
		"sub.loading": "Chargement du modèle…",
		"sub.listening": "À l'écoute du son de l'ordinateur…",
		"sub.listening.apps": "À l'écoute des programmes choisis…",
		"sub.waiting": "En attente du son des programmes choisis…",
		"sub.restarting": "La reconnaissance redémarre…",
		"sub.err.nomodel": "Sous-titres : aucun modèle n'est installé pour leur langue",
		"sub.err.engine": "Sous-titres : le moteur de reconnaissance n'a pas démarré",
		"sub.err.device": "Sous-titres : aucun périphérique de lecture à écouter",
		"sub.err.lost": "Sous-titres arrêtés : le moteur de reconnaissance a planté à répétition",
		"app.name": "{app}", "already.running": "L'application est déjà lancée (icône de la barre).",
		"err.title": "{app} — erreur", "cfg.err.title": "{app} — erreur de configuration",
		"err.details": "\n\nDétails dans {log}", "err.hook": "Échec du hook clavier : %s",
		"err.mic": "Microphone : %s", "err.hotkey.cfg": "Raccourci dans config.json : %s",
		"err.model.notfound": "Modèle introuvable : %s\nRecompilez le projet (.\\build.ps1) ou corrigez \"model\" dans config.json",
		"err.server.repeat":  "whisper-server plante en boucle — voir {log}",
		"err.server.dead":    "Le serveur %s ne répond pas (server_url/server_autostart dans config.json)",
		"err.server.timeout": "whisper-server n'a pas répondu en %s",
		"err.server.start":   "whisper-server s'est arrêté au démarrage (voir log)",
		"err.srv.noaddr":    "le serveur de reconnaissance distant n’est pas configuré — renseignez son adresse dans les réglages",
		"err.webview":        "La fenêtre des réglages nécessite Microsoft WebView2 Runtime (inclus dans Windows 11).\nInstallez-le ou modifiez config.json manuellement.",
		"status.loading":     "Chargement du modèle…", "status.ready": "Prêt — maintenez %s et parlez",
		"status.recording": "Enregistrement…", "status.transcribing": "Reconnaissance…", "status.disabled": "Désactivé",
		"status.server.restart": "Serveur planté, redémarrage…", "status.cfg.err": "Erreur dans config.json (voir log)",
		"menu.settings": "Réglages…", "menu.enable": "Activer", "menu.disable": "Désactiver",
		"menu.open.config": "Ouvrir config.json", "menu.open.log": "Ouvrir le log",
		"menu.about": "À propos", "menu.quit": "Quitter",
		"err.port.busy": "Le port %d est occupé par un autre programme. Changez le port dans les réglages.",
		"ov.speak": "Parlez…", "ov.transcribing": "Reconnaissance", "ov.asking": "En attente de votre réponse", "ov.inserted": "Inséré : %d caractères", "ov.left": "%d s restantes", "ov.esc": "1…9 · Entrée · Échap annule", "err.net.dns": "Pas de connexion à %s — vérifiez internet", "err.net.timeout": "Le serveur n'a pas répondu à temps — réessayez", "err.net.down": "Connexion impossible — vérifiez internet", "err.net.cert": "La connexion n'est pas sécurisée — vérifiez la date et l'antivirus", "err.answer": "Le serveur a répondu de façon incompréhensible — réessayez plus tard", "err.file.missing": "Fichier introuvable", "err.file.denied": "Pas d'accès au fichier — fermez le programme qui le retient", "err.disk.full": "Le disque est plein", "err.cancelled": "Annulé", "err.generic": "Cela n'a pas fonctionné — détails dans le journal", "err.server.launch": "Impossible de lancer %s — vérifiez le chemin du serveur dans Système",
		"ov.err.recognize": "Erreur de reconnaissance (voir log)", "ov.err.paste": "Non collé — le texte est dans le dernier résultat",
		"ov.moved":  "La fenêtre a changé — le texte est dans le presse-papiers",
		"copy.ok":   "Copié",
		"copy.none": "Rien à copier",
		"copy.fail": "Copie impossible : %s",
		"mic.busy":  "Une dictée est en cours, impossible de vérifier", "mic.check.ok": "Bon signal : crête %.0f dB, parole sur %.0f%% de l'enregistrement",
		"mic.check.quiet": "Trop faible : crête %.0f dB — montez le niveau du micro dans Windows ou rapprochez-vous", "mic.check.clipped": "Saturation : %.1f%% des échantillons écrêtés — baissez le niveau du micro", "mic.check.silent": "Aucune parole entendue — vérifiez que le bon micro est choisi et qu'il n'est pas coupé",
		"ov.quiet": "Trop faible, presque rien n'a été entendu", "ov.clipped": "Saturation — le son a été écrêté",
		"ov.cmd.cancelled": "Annulé à la voix",
		"ov.undo.done": "Effacé : %d caractères", "ov.undo.none": "Rien à effacer", "ov.undo.typed": "Non effacé : vous avez tapé ou cliqué depuis",
		"ov.undo.window": "Non effacé : une autre fenêtre", "ov.undo.sent": "Non effacé : déjà envoyé avec Entrée", "ov.undo.old": "Non effacé : inséré il y a trop longtemps",
		"ov.undo.breaks": "Non effacé : le texte contenait des sauts de ligne", "ov.undo.long": "Non effacé : le texte est trop long", "ov.undo.moved": "Effacement interrompu : la fenêtre a changé",
		"ov.shape.next": "Phrase suivante : %s", "cmd.heading": "titre", "cmd.list": "liste", "cmd.capital": "majuscule", "cmd.quotes": "entre guillemets", "cmd.nostop": "sans point",
		"ov.silence":       "Silence — rien reconnu", "ov.server.loading": "Le serveur charge encore",
		"ov.stop.silence":  "Arrêté sur un silence",
		"ov.tooshort":  "Trop court — maintenez les touches plus longtemps",
		"ov.cancelled": "Annulé", "ov.editing": "Édition : %s", "ov.translating": "Traduction",
		"ov.llm.needed": "Cette langue nécessite le module LLM", "td.title": "Traduire vers :", "td.plain": "Traduire dans la langue source",
		"cap.title": "{app} — raccourci", "cap.prompt": "Appuyez une nouvelle combinaison\n\nactuel : %s   ·   Échap — annuler",
		"cap.selected": "Choisi : %s", "cap.cancelled": "Annulé", "hk.taken": "%s est pris par Windows : %s. La dictée risque de ne jamais démarrer", "hk.lock": "verrouiller l'ordinateur", "hk.desktop": "afficher le bureau", "hk.explorer": "explorateur de fichiers", "hk.run": "fenêtre Exécuter", "hk.settings": "paramètres Windows", "hk.search": "recherche", "hk.center": "centre de notifications", "hk.menu": "menu avancé", "hk.clipboard": "historique du presse-papiers", "hk.gamebar": "barre de jeu", "hk.voice": "saisie vocale Windows", "hk.project": "projeter sur un écran", "hk.tasks": "affichage des tâches", "hk.layout": "changer de disposition", "hk.newdesktop": "nouveau bureau", "hk.closedesktop": "fermer le bureau", "hk.snip": "outil capture d'écran", "hk.switch": "changer de fenêtre", "hk.close": "fermer la fenêtre", "hk.cycle": "parcourir les fenêtres", "hk.start": "menu Démarrer", "hk.taskmgr": "gestionnaire des tâches", "hk.secure": "écran de sécurité",
		"model.switching": "Changement de modèle — redémarrage…", "model.del.active": "Impossible de supprimer le modèle actif",
		"model.del.ok":   "Modèle supprimé",
		"pack.del.ok": "Pack de langue supprimé",
		"pack.kept": "La paire a quitté la liste, mais son pack reste : une autre paire en a besoin",
		"about.text":     "{app} %s\n\nVoix → texte à la position du curseur.\nPlacez le curseur, maintenez %s, parlez, relâchez — le texte s'insère.\n\nReconnaissance : whisper.cpp, entièrement locale et hors ligne.\nModèle : %s (langue : %s)\n\nRéglages : clic sur l'icône ou config.json.\nLogs : {log} (max ~2 Mo).",
		"status.nomodel": "Aucun modèle de reconnaissance téléchargé — choisissez-en un dans les réglages",
		"tf.title": "%s ne traduit pas. Traduire quand même ?",
		"tf.yes": "Oui, via %s",
		"tf.no": "Tel quel",
		"hk.lone": "%s est une touche seule : tant qu'elle sert de raccourci, on ne peut plus la taper normalement",
		"snd.ok": "niveau correct",
		"snd.quiet": "faible — parlez plus près du micro",
		"snd.clipped": "trop fort, le son a saturé",
		"snd.silent": "silence dans l’enregistrement",
		"status.parked": "Modèles déchargés — la prochaine dictée les recharge",
		"status.nomodel.lang": "Pour %s, le modèle %s n’est pas installé — ouvrez « Langues »",
		"menu.lastcopy":  "Copier le dernier résultat",
		"ov.copied":      "Copié dans le presse-papiers", "ov.kept": "Annulé — le texte reste dans le dernier résultat",
		"ov.llm.skipped": "Inséré sans le profil « %s »",
		"fd.title":       "Le focus a changé — insérer ?", "fd.here": "Insérer ici", "fd.copy": "Copier",
		"fd.keep":            "Garder",
		"ov.err.mic":         "Microphone indisponible — vérifiez le périphérique dans les réglages",
		"ov.notranslate":     "Le modèle actif ne sait pas traduire — inséré tel que reconnu",
		"ov.engine.fallback": "L'autre moteur n'a pas démarré — on garde l'actuel",
		"route.speech":       "Parole en %s", "route.other": "Autres langues", "route.translate": "Traduction",
		"route.lang.auto":    "n'importe quelle langue",
		"route.why.language": "plus précis ici, avec la ponctuation", "route.why.otherlang": "99 langues",
		"route.why.translate": "seul Whisper traduit", "route.why.notinstalled": "le modèle russe n'est pas installé",
		"route.why.unknownlang": "aucune langue définie — seul Whisper la détecte", "route.why.forced": "forcé dans config.json",
		"status.line": "Prêt · %s · %.1f Go libres", "state.ram.free": "%d Mo libres",
		"ago.now": "à l'instant", "ago.min": "il y a %d min", "ago.hour": "il y a %d h",
		"chars": "%d caractères", "inserted.into": "inséré dans %s",
		"punct.prompt":         "Ajoute la ponctuation et les majuscules. Ne change pas les mots, ne traduis pas, n'ajoute rien. Renvoie uniquement le texte corrigé.",
		"err.sherpa.notfound":  "reconnaissance sherpa introuvable : %s",
		"err.sherpa.start":     "sherpa-server s'est arrêté au démarrage (voir le journal)",
		"err.sherpa.translate": "ce modèle ne sait pas traduire",
		"err.sherpa.model":     "Fichier de modèle introuvable : %s — téléchargez-le dans les réglages ou corrigez sherpa_model dans config.json",
		"err.hotkey.dup":       "Le raccourci « %s » est attribué deux fois — les raccourcis doivent être uniques",
		"cfg.err.recovered":    "config.json est corrompu (%s).\nLe fichier a été enregistré sous %s et les réglages ont été réinitialisés.",
		"err.disk.space":       "espace disque faible : %d Mo libres, ~%d Mo nécessaires",
		"err.model.dir":       "impossible de créer le dossier %s — vérifiez les droits d'accès",
		"err.save":             "réglages non enregistrés : %s — les anciens sont conservés",
		"err.port":             "le port %d ne convient pas : choisissez un nombre entre 1024 et 65535",
		"err.nolangs":          "laissez au moins une langue pour la question de traduction",
		"ov.mic.lost":          "Micro débranché — enregistrement interrompu",
		"err.hash":             "le fichier téléchargé est endommagé — réessayez",
		"models.check.ok":      "Modèles vérifiés : %d — tous les fichiers sont intacts",
		"models.check.none":    "Rien à vérifier — aucun modèle installé n'a d'empreinte de référence",
		"models.check.bad":     "Fichiers endommagés : %s — téléchargez le modèle à nouveau",
		"hist.insert.gone":     "entrée introuvable",
		"ov.aim": "Cliquez le champ où coller · Échap annule",
		"hist.aim.armed": "cliquez le champ où coller",
		"hist.aim.busy": "j'attends déjà un clic",
		"hist.aim.off": "collage annulé",
		"hist.insert.nowin":    "rien où coller — le texte est dans le presse-papiers",
		"hist.insert.ok":       "collé dans « %s »",
		"lists.bad":            "ce fichier ne convient pas",
		"lists.saved":          "enregistré dans %s",
		"lists.added":          "ajoutés : %d, ignorés : %d",
		"lists.save.title":     "Où enregistrer les listes",
		"lists.open.title":     "Quel fichier charger",
		"un.title":             "{app} — Désinstallation", "un.confirm": "Supprimer {app} de cet ordinateur ?",
		"un.data": "Supprimer aussi les réglages, les modèles téléchargés et les transcriptions des sous-titres ?", "un.done": "{app} a été supprimé.",
		"srv.restarting": "Redémarrage de la reconnaissance avec les nouveaux réglages…",
	}
	msgs["es"] = map[string]string{
		"menu.sub.start": "Iniciar subtítulos",
		"menu.sub.stop": "Detener subtítulos",
		"sub.title": "Subtítulos",
		"sub.title.tr": "Traducción",
		"sub.follow": "a lo último ↓",
		"sub.loading": "Cargando el modelo…",
		"sub.listening": "Escuchando el sonido del ordenador…",
		"sub.listening.apps": "Escuchando los programas elegidos…",
		"sub.waiting": "Esperando sonido de los programas elegidos…",
		"sub.restarting": "El reconocimiento se está reiniciando…",
		"sub.err.nomodel": "Subtítulos: no hay ningún modelo instalado para su idioma",
		"sub.err.engine": "Subtítulos: el motor de reconocimiento no arrancó",
		"sub.err.device": "Subtítulos: no hay ningún dispositivo de reproducción que escuchar",
		"sub.err.lost": "Subtítulos detenidos: el motor de reconocimiento fallaba una y otra vez",
		"app.name": "{app}", "already.running": "La aplicación ya está en ejecución (icono de bandeja).",
		"err.title": "{app} — error", "cfg.err.title": "{app} — error de configuración",
		"err.details": "\n\nDetalles en {log}", "err.hook": "Fallo del hook de teclado: %s",
		"err.mic": "Micrófono: %s", "err.hotkey.cfg": "Atajo en config.json: %s",
		"err.model.notfound": "Modelo no encontrado: %s\nRecompile el proyecto (.\\build.ps1) o corrija \"model\" en config.json",
		"err.server.repeat":  "whisper-server falla repetidamente — vea {log}",
		"err.server.dead":    "El servidor %s no responde (server_url/server_autostart en config.json)",
		"err.server.timeout": "whisper-server no respondió en %s",
		"err.server.start":   "whisper-server terminó al iniciar (vea el log)",
		"err.srv.noaddr":    "el servidor de reconocimiento remoto no está configurado: indique su dirección en los ajustes",
		"err.webview":        "La ventana de ajustes requiere Microsoft WebView2 Runtime (incluido en Windows 11).\nInstálelo o edite config.json manualmente.",
		"status.loading":     "Cargando modelo…", "status.ready": "Listo — mantenga %s y hable",
		"status.recording": "Grabando…", "status.transcribing": "Reconociendo…", "status.disabled": "Desactivado",
		"status.server.restart": "Servidor caído, reiniciando…", "status.cfg.err": "Error en config.json (vea el log)",
		"menu.settings": "Ajustes…", "menu.enable": "Activar", "menu.disable": "Desactivar",
		"menu.open.config": "Abrir config.json", "menu.open.log": "Abrir log",
		"menu.about": "Acerca de", "menu.quit": "Salir",
		"err.port.busy": "El puerto %d está ocupado por otro programa. Cambia el puerto en los ajustes.",
		"ov.speak": "Hable…", "ov.transcribing": "Reconociendo", "ov.asking": "Esperando tu respuesta", "ov.inserted": "Insertado: %d caracteres", "ov.left": "quedan %d s", "ov.esc": "1…9 · Enter · Esc cancela", "err.net.dns": "Sin conexión con %s — revise internet", "err.net.timeout": "El servidor no respondió a tiempo — inténtelo otra vez", "err.net.down": "No se pudo conectar — revise internet", "err.net.cert": "La conexión no es segura — revise la fecha y el antivirus", "err.answer": "El servidor respondió de forma incomprensible — inténtelo más tarde", "err.file.missing": "Archivo no encontrado", "err.file.denied": "Sin acceso al archivo — cierre el programa que lo retiene", "err.disk.full": "El disco está lleno", "err.cancelled": "Cancelado", "err.generic": "No funcionó — los detalles están en el registro", "err.server.launch": "No se pudo iniciar %s — revise la ruta del servidor en Sistema",
		"ov.err.recognize": "Error de reconocimiento (vea el log)", "ov.err.paste": "No se pegó: el texto está en el último resultado",
		"ov.moved":  "La ventana cambió: el texto está en el portapapeles",
		"copy.ok":   "Copiado",
		"copy.none": "Nada que copiar",
		"copy.fail": "No se pudo copiar: %s",
		"mic.busy":  "Hay un dictado en curso, ahora no se puede comprobar", "mic.check.ok": "Se oye bien: pico %.0f dB, voz en el %.0f%% de la grabación",
		"mic.check.quiet": "Demasiado bajo: pico %.0f dB — sube el nivel del micrófono en Windows o acércate", "mic.check.clipped": "Saturación: %.1f%% de muestras recortadas — baja el nivel del micrófono", "mic.check.silent": "No se oye voz — comprueba que el micrófono elegido es el correcto y no está silenciado",
		"ov.quiet": "Demasiado bajo, casi no se oyó nada", "ov.clipped": "Saturación: el sonido se recortó",
		"ov.cmd.cancelled": "Cancelado por voz",
		"ov.undo.done": "Borrado: %d caracteres", "ov.undo.none": "Nada que borrar", "ov.undo.typed": "No se borró: escribiste o hiciste clic después",
		"ov.undo.window": "No se borró: otra ventana", "ov.undo.sent": "No se borró: ya se envió con Enter", "ov.undo.old": "No se borró: se insertó hace demasiado",
		"ov.undo.breaks": "No se borró: el texto tenía saltos de línea", "ov.undo.long": "No se borró: el texto es demasiado largo", "ov.undo.moved": "Borrado interrumpido: la ventana cambió",
		"ov.shape.next": "Siguiente frase: %s", "cmd.heading": "título", "cmd.list": "lista", "cmd.capital": "mayúscula", "cmd.quotes": "entre comillas", "cmd.nostop": "sin punto",
		"ov.silence":       "Silencio — nada reconocido", "ov.server.loading": "El servidor aún carga",
		"ov.stop.silence":  "Detenido por silencio",
		"ov.tooshort":  "Demasiado corto: mantén las teclas más tiempo",
		"ov.cancelled": "Cancelado", "ov.editing": "Editando: %s", "ov.translating": "Traduciendo",
		"ov.llm.needed": "Este idioma requiere el módulo LLM", "td.title": "Traducir a:", "td.plain": "Traducir al idioma de origen",
		"cap.title": "{app} — atajo", "cap.prompt": "Pulse una nueva combinación\n\nactual: %s   ·   Esc — cancelar",
		"cap.selected": "Elegido: %s", "cap.cancelled": "Cancelado", "hk.taken": "%s lo usa Windows: %s. Puede que el dictado no empiece nunca", "hk.lock": "bloquear el equipo", "hk.desktop": "mostrar el escritorio", "hk.explorer": "explorador de archivos", "hk.run": "ventana Ejecutar", "hk.settings": "configuración de Windows", "hk.search": "búsqueda", "hk.center": "centro de notificaciones", "hk.menu": "menú avanzado", "hk.clipboard": "historial del portapapeles", "hk.gamebar": "barra de juego", "hk.voice": "escritura por voz de Windows", "hk.project": "proyectar en pantalla", "hk.tasks": "vista de tareas", "hk.layout": "cambiar la distribución", "hk.newdesktop": "escritorio nuevo", "hk.closedesktop": "cerrar el escritorio", "hk.snip": "herramienta de recortes", "hk.switch": "cambiar de ventana", "hk.close": "cerrar la ventana", "hk.cycle": "recorrer ventanas", "hk.start": "menú Inicio", "hk.taskmgr": "administrador de tareas", "hk.secure": "pantalla de seguridad",
		"model.switching": "Cambiando modelo — reiniciando…", "model.del.active": "No se puede borrar el modelo activo",
		"model.del.ok":   "Modelo borrado",
		"pack.del.ok": "Paquete de idioma borrado",
		"pack.kept": "El par salió de la lista, pero su paquete se queda: otro par lo necesita",
		"about.text":     "{app} %s\n\nVoz → texto en la posición del cursor.\nColoque el cursor, mantenga %s, hable, suelte — el texto se inserta.\n\nReconocimiento: whisper.cpp, totalmente local y sin conexión.\nModelo: %s (idioma: %s)\n\nAjustes: clic en el icono o config.json.\nLogs: {log} (máx ~2 MB).",
		"status.nomodel": "No hay ningún modelo descargado — elige uno en los ajustes",
		"tf.title": "%s no traduce. ¿Traducir de todos modos?",
		"tf.yes": "Sí, con %s",
		"tf.no": "Tal cual",
		"hk.lone": "%s es una sola tecla: mientras sea el atajo, no se podrá teclear con normalidad",
		"snd.ok": "nivel correcto",
		"snd.quiet": "bajo — hable más cerca del micrófono",
		"snd.clipped": "demasiado alto, el sonido se recortó",
		"snd.silent": "silencio en la grabación",
		"status.parked": "Modelos descargados — el próximo dictado los vuelve a cargar",
		"status.nomodel.lang": "Para %s no está instalado el modelo %s — abra «Idiomas»",
		"menu.lastcopy":  "Copiar el último resultado",
		"ov.copied":      "Copiado al portapapeles", "ov.kept": "Cancelado — el texto queda en el último resultado",
		"ov.llm.skipped": "Insertado sin el perfil «%s»",
		"fd.title":       "Cambió el foco, ¿insertar?", "fd.here": "Insertar aquí", "fd.copy": "Copiar",
		"fd.keep":            "Conservar",
		"ov.err.mic":         "Micrófono no disponible — revisa el dispositivo en los ajustes",
		"ov.notranslate":     "El modelo activo no traduce — insertado tal como se reconoció",
		"ov.engine.fallback": "El otro motor no arrancó — se sigue con el actual",
		"route.speech":       "Habla en %s", "route.other": "Otros idiomas", "route.translate": "Traducción",
		"route.lang.auto":    "cualquier idioma",
		"route.why.language": "más preciso aquí, con puntuación", "route.why.otherlang": "99 idiomas",
		"route.why.translate": "solo Whisper traduce", "route.why.notinstalled": "el modelo ruso no está instalado",
		"route.why.unknownlang": "sin idioma definido — solo Whisper lo detecta", "route.why.forced": "forzado en config.json",
		"status.line": "Listo · %s · %.1f GB libres", "state.ram.free": "%d MB libres",
		"ago.now": "ahora mismo", "ago.min": "hace %d min", "ago.hour": "hace %d h",
		"chars": "%d caracteres", "inserted.into": "insertado en %s",
		"punct.prompt":         "Añade puntuación y mayúsculas. No cambies las palabras, no traduzcas, no añadas nada. Devuelve solo el texto corregido.",
		"err.sherpa.notfound":  "no se encuentra el reconocedor sherpa: %s",
		"err.sherpa.start":     "sherpa-server se cerró al arrancar (mira el registro)",
		"err.sherpa.translate": "este modelo no puede traducir",
		"err.sherpa.model":     "No se encuentra el archivo del modelo: %s — descárgalo en los ajustes o corrige sherpa_model en config.json",
		"err.hotkey.dup":       "El atajo «%s» está asignado dos veces — los atajos deben ser únicos",
		"cfg.err.recovered":    "config.json está dañado (%s).\nEl archivo se guardó como %s y los ajustes volvieron a los valores por defecto.",
		"err.disk.space":       "poco espacio en disco: %d MB libres, ~%d MB necesarios",
		"err.model.dir":       "no se pudo crear la carpeta %s — comprueba el acceso",
		"err.save":             "ajustes no guardados: %s — se mantienen los anteriores",
		"err.port":             "el puerto %d no sirve: elige un número entre 1024 y 65535",
		"err.nolangs":          "deja al menos un idioma para la pregunta de traducción",
		"ov.mic.lost":          "Micrófono desconectado: grabación interrumpida",
		"err.hash":             "el archivo descargado está dañado: inténtalo de nuevo",
		"models.check.ok":      "Modelos comprobados: %d, todos los archivos están intactos",
		"models.check.none":    "Nada que comprobar: ningún modelo instalado tiene hash de referencia",
		"models.check.bad":     "Archivos dañados: %s — descarga el modelo de nuevo",
		"hist.insert.gone":     "no se encuentra la entrada",
		"ov.aim": "Haga clic en el campo donde pegar · Esc cancela",
		"hist.aim.armed": "haga clic en el campo donde pegar",
		"hist.aim.busy": "ya estoy esperando un clic",
		"hist.aim.off": "pegado cancelado",
		"hist.insert.nowin":    "no hay dónde pegar: el texto está en el portapapeles",
		"hist.insert.ok":       "pegado en «%s»",
		"lists.bad":            "este archivo no sirve",
		"lists.saved":          "guardado en %s",
		"lists.added":          "añadidos: %d, omitidos: %d",
		"lists.save.title":     "Dónde guardar las listas",
		"lists.open.title":     "Qué archivo cargar",
		"un.title":             "{app} — Desinstalación", "un.confirm": "¿Quitar {app} de este equipo?",
		"un.data": "¿Borrar también los ajustes, los modelos descargados y las transcripciones de subtítulos?", "un.done": "{app} se ha quitado.",
		"srv.restarting": "Reiniciando el reconocedor con los nuevos ajustes…",
	}
	msgs["it"] = map[string]string{
		"menu.sub.start": "Avvia i sottotitoli",
		"menu.sub.stop": "Ferma i sottotitoli",
		"sub.title": "Sottotitoli",
		"sub.title.tr": "Traduzione",
		"sub.follow": "all'ultimo ↓",
		"sub.loading": "Caricamento del modello…",
		"sub.listening": "In ascolto del suono del computer…",
		"sub.listening.apps": "In ascolto dei programmi scelti…",
		"sub.waiting": "In attesa dell'audio dei programmi scelti…",
		"sub.restarting": "Il riconoscimento si sta riavviando…",
		"sub.err.nomodel": "Sottotitoli: nessun modello installato per la loro lingua",
		"sub.err.engine": "Sottotitoli: il motore di riconoscimento non è partito",
		"sub.err.device": "Sottotitoli: nessun dispositivo di riproduzione da ascoltare",
		"sub.err.lost": "Sottotitoli fermati: il motore di riconoscimento continuava a cadere",
		"app.name": "{app}", "already.running": "L'applicazione è già in esecuzione (icona nella tray).",
		"err.title": "{app} — errore", "cfg.err.title": "{app} — errore di configurazione",
		"err.details": "\n\nDettagli in {log}", "err.hook": "Hook tastiera non riuscito: %s",
		"err.mic": "Microfono: %s", "err.hotkey.cfg": "Scorciatoia in config.json: %s",
		"err.model.notfound": "Modello non trovato: %s\nRicompilare il progetto (.\\build.ps1) o correggere \"model\" in config.json",
		"err.server.repeat":  "whisper-server continua a bloccarsi — vedi {log}",
		"err.server.dead":    "Il server %s non risponde (server_url/server_autostart in config.json)",
		"err.server.timeout": "whisper-server non ha risposto entro %s",
		"err.server.start":   "whisper-server terminato all'avvio (vedi log)",
		"err.srv.noaddr":    "il server di riconoscimento remoto non è configurato — imposta il suo indirizzo nelle impostazioni",
		"err.webview":        "La finestra impostazioni richiede Microsoft WebView2 Runtime (incluso in Windows 11).\nInstallalo o modifica config.json manualmente.",
		"status.loading":     "Caricamento modello…", "status.ready": "Pronto — tieni %s e parla",
		"status.recording": "Registrazione…", "status.transcribing": "Riconoscimento…", "status.disabled": "Disattivato",
		"status.server.restart": "Server bloccato, riavvio…", "status.cfg.err": "Errore in config.json (vedi log)",
		"menu.settings": "Impostazioni…", "menu.enable": "Attiva", "menu.disable": "Disattiva",
		"menu.open.config": "Apri config.json", "menu.open.log": "Apri log",
		"menu.about": "Informazioni", "menu.quit": "Esci",
		"err.port.busy": "La porta %d è occupata da un altro programma. Cambia la porta nelle impostazioni.",
		"ov.speak": "Parla…", "ov.transcribing": "Riconoscimento", "ov.asking": "Attendo la tua risposta", "ov.inserted": "Inserito: %d caratteri", "ov.left": "%d s rimasti", "ov.esc": "1…9 · Invio · Esc annulla", "err.net.dns": "Nessuna connessione a %s — controlla internet", "err.net.timeout": "Il server non ha risposto in tempo — riprova", "err.net.down": "Impossibile connettersi — controlla internet", "err.net.cert": "La connessione non è sicura — controlla la data e l'antivirus", "err.answer": "Il server ha risposto in modo incomprensibile — riprova più tardi", "err.file.missing": "File non trovato", "err.file.denied": "Nessun accesso al file — chiudi il programma che lo tiene", "err.disk.full": "Il disco è pieno", "err.cancelled": "Annullato", "err.generic": "Non ha funzionato — i dettagli sono nel registro", "err.server.launch": "Impossibile avviare %s — controlla il percorso del server in Sistema",
		"ov.err.recognize": "Errore di riconoscimento (vedi log)", "ov.err.paste": "Non incollato: il testo è nell'ultimo risultato",
		"ov.moved":  "La finestra è cambiata: il testo è negli appunti",
		"copy.ok":   "Copiato",
		"copy.none": "Niente da copiare",
		"copy.fail": "Impossibile copiare: %s",
		"mic.busy":  "C'è una dettatura in corso, ora non si può controllare", "mic.check.ok": "Si sente bene: picco %.0f dB, voce nel %.0f%% della registrazione",
		"mic.check.quiet": "Troppo basso: picco %.0f dB — alza il livello del microfono in Windows o avvicinati", "mic.check.clipped": "Distorsione: %.1f%% dei campioni tagliati — abbassa il livello del microfono", "mic.check.silent": "Nessuna voce sentita — controlla che sia scelto il microfono giusto e non sia muto",
		"ov.quiet": "Troppo basso, non si è sentito quasi nulla", "ov.clipped": "Distorsione: il suono è stato tagliato",
		"ov.cmd.cancelled": "Annullato a voce",
		"ov.undo.done": "Cancellati: %d caratteri", "ov.undo.none": "Niente da cancellare", "ov.undo.typed": "Non cancellato: hai scritto o cliccato nel frattempo",
		"ov.undo.window": "Non cancellato: un'altra finestra", "ov.undo.sent": "Non cancellato: già inviato con Invio", "ov.undo.old": "Non cancellato: inserito troppo tempo fa",
		"ov.undo.breaks": "Non cancellato: il testo andava a capo", "ov.undo.long": "Non cancellato: il testo è troppo lungo", "ov.undo.moved": "Cancellazione interrotta: la finestra è cambiata",
		"ov.shape.next": "Prossima frase: %s", "cmd.heading": "titolo", "cmd.list": "elenco", "cmd.capital": "maiuscola", "cmd.quotes": "tra virgolette", "cmd.nostop": "senza punto",
		"ov.silence":       "Silenzio — nulla riconosciuto", "ov.server.loading": "Il server sta ancora caricando",
		"ov.stop.silence":  "Fermato dal silenzio",
		"ov.tooshort":  "Troppo breve — tieni premuti i tasti più a lungo",
		"ov.cancelled": "Annullato", "ov.editing": "Modifica: %s", "ov.translating": "Traduzione",
		"ov.llm.needed": "Questa lingua richiede il modulo LLM", "td.title": "Traduci in:", "td.plain": "Tradurre nella lingua di partenza",
		"cap.title": "{app} — scorciatoia", "cap.prompt": "Premi una nuova combinazione\n\nattuale: %s   ·   Esc — annulla",
		"cap.selected": "Scelto: %s", "cap.cancelled": "Annullato", "hk.taken": "%s è occupata da Windows: %s. La dettatura potrebbe non partire", "hk.lock": "bloccare il computer", "hk.desktop": "mostrare il desktop", "hk.explorer": "esplora file", "hk.run": "finestra Esegui", "hk.settings": "impostazioni di Windows", "hk.search": "ricerca", "hk.center": "centro notifiche", "hk.menu": "menu avanzato", "hk.clipboard": "cronologia appunti", "hk.gamebar": "barra di gioco", "hk.voice": "dettatura di Windows", "hk.project": "proiettare su schermo", "hk.tasks": "visualizzazione attività", "hk.layout": "cambio layout", "hk.newdesktop": "nuovo desktop", "hk.closedesktop": "chiudere il desktop", "hk.snip": "strumento di cattura", "hk.switch": "cambiare finestra", "hk.close": "chiudere la finestra", "hk.cycle": "scorrere le finestre", "hk.start": "menu Start", "hk.taskmgr": "gestione attività", "hk.secure": "schermata di sicurezza",
		"model.switching": "Cambio modello — riavvio…", "model.del.active": "Impossibile eliminare il modello attivo",
		"model.del.ok":   "Modello eliminato",
		"pack.del.ok": "Pacchetto di lingua eliminato",
		"pack.kept": "La coppia è uscita dall'elenco, ma il suo pacchetto resta: serve a un'altra coppia",
		"about.text":     "{app} %s\n\nVoce → testo alla posizione del cursore.\nPosiziona il cursore, tieni %s, parla, rilascia — il testo viene inserito.\n\nRiconoscimento: whisper.cpp, completamente locale e offline.\nModello: %s (lingua: %s)\n\nImpostazioni: clic sull'icona o config.json.\nLog: {log} (max ~2 MB).",
		"status.nomodel": "Nessun modello di riconoscimento scaricato — scegline uno nelle impostazioni",
		"tf.title": "%s non traduce. Tradurre comunque?",
		"tf.yes": "Sì, con %s",
		"tf.no": "Così com’è",
		"hk.lone": "%s è un tasto singolo: finché è la scorciatoia, non si può più digitare normalmente",
		"snd.ok": "livello a posto",
		"snd.quiet": "piano — parlate più vicino al microfono",
		"snd.clipped": "troppo forte, il suono è saturato",
		"snd.silent": "silenzio nella registrazione",
		"status.parked": "Modelli scaricati — la prossima dettatura li ricarica",
		"status.nomodel.lang": "Per %s il modello %s non è installato — aprite «Lingue»",
		"menu.lastcopy":  "Copia l'ultimo risultato",
		"ov.copied":      "Copiato negli appunti", "ov.kept": "Annullato — il testo resta nell'ultimo risultato",
		"ov.llm.skipped": "Inserito senza il profilo «%s»",
		"fd.title":       "Il focus è cambiato — inserire?", "fd.here": "Inserisci qui", "fd.copy": "Copia",
		"fd.keep":            "Tieni",
		"ov.err.mic":         "Microfono non disponibile — controlla il dispositivo nelle impostazioni",
		"ov.notranslate":     "Il modello attivo non traduce — inserito così com'è stato riconosciuto",
		"ov.engine.fallback": "L'altro motore non è partito — si resta su quello attuale",
		"route.speech":       "Parlato in %s", "route.other": "Altre lingue", "route.translate": "Traduzione",
		"route.lang.auto":    "qualsiasi lingua",
		"route.why.language": "qui è più preciso, con la punteggiatura", "route.why.otherlang": "99 lingue",
		"route.why.translate": "solo Whisper traduce", "route.why.notinstalled": "il modello russo non è installato",
		"route.why.unknownlang": "nessuna lingua impostata — solo Whisper la riconosce", "route.why.forced": "forzato in config.json",
		"status.line": "Pronto · %s · %.1f GB liberi", "state.ram.free": "%d MB liberi",
		"ago.now": "proprio ora", "ago.min": "%d min fa", "ago.hour": "%d h fa",
		"chars": "%d caratteri", "inserted.into": "inserito in %s",
		"punct.prompt":         "Aggiungi punteggiatura e maiuscole. Non cambiare le parole, non tradurre, non aggiungere nulla. Restituisci solo il testo corretto.",
		"err.sherpa.notfound":  "riconoscitore sherpa non trovato: %s",
		"err.sherpa.start":     "sherpa-server si è chiuso durante l'avvio (vedi il registro)",
		"err.sherpa.translate": "questo modello non sa tradurre",
		"err.sherpa.model":     "File del modello non trovato: %s — scaricalo nelle impostazioni o correggi sherpa_model in config.json",
		"err.hotkey.dup":       "La scorciatoia «%s» è assegnata due volte — le scorciatoie devono essere uniche",
		"cfg.err.recovered":    "config.json è danneggiato (%s).\nIl file è stato salvato come %s e le impostazioni sono tornate ai valori predefiniti.",
		"err.disk.space":       "poco spazio su disco: %d MB liberi, ~%d MB necessari",
		"err.model.dir":       "non è stato possibile creare la cartella %s — controlla i permessi",
		"err.save":             "impostazioni non salvate: %s — restano quelle di prima",
		"err.port":             "la porta %d non va bene: scegli un numero tra 1024 e 65535",
		"err.nolangs":          "lascia almeno una lingua per la domanda sulla traduzione",
		"ov.mic.lost":          "Microfono scollegato: registrazione interrotta",
		"err.hash":             "il file scaricato è danneggiato — riprova",
		"models.check.ok":      "Modelli controllati: %d — tutti i file sono integri",
		"models.check.none":    "Niente da controllare: nessun modello installato ha un hash di riferimento",
		"models.check.bad":     "File danneggiati: %s — scarica di nuovo il modello",
		"hist.insert.gone":     "voce non trovata",
		"ov.aim": "Clicca il campo dove incollare · Esc annulla",
		"hist.aim.armed": "clicca il campo dove incollare",
		"hist.aim.busy": "sto già aspettando un clic",
		"hist.aim.off": "incollaggio annullato",
		"hist.insert.nowin":    "non c'è dove incollare: il testo è negli appunti",
		"hist.insert.ok":       "incollato in «%s»",
		"lists.bad":            "questo file non va bene",
		"lists.saved":          "salvato in %s",
		"lists.added":          "aggiunti: %d, saltati: %d",
		"lists.save.title":     "Dove salvare le liste",
		"lists.open.title":     "Quale file caricare",
		"un.title":             "{app} — Disinstallazione", "un.confirm": "Rimuovere {app} da questo computer?",
		"un.data": "Eliminare anche impostazioni, modelli scaricati e trascrizioni dei sottotitoli?", "un.done": "{app} è stato rimosso.",
		"srv.restarting": "Riavvio del riconoscitore con le nuove impostazioni…",
	}
	msgs["pl"] = map[string]string{
		"menu.sub.start": "Włącz napisy",
		"menu.sub.stop": "Wyłącz napisy",
		"sub.title": "Napisy",
		"sub.title.tr": "Tłumaczenie",
		"sub.follow": "do najnowszego ↓",
		"sub.loading": "Wczytuję model…",
		"sub.listening": "Słucham dźwięku komputera…",
		"sub.listening.apps": "Słucham wybranych programów…",
		"sub.waiting": "Czekam na dźwięk z wybranych programów…",
		"sub.restarting": "Rozpoznawanie uruchamia się ponownie…",
		"sub.err.nomodel": "Napisy: dla ich języka nie zainstalowano modelu",
		"sub.err.engine": "Napisy: silnik rozpoznawania nie wystartował",
		"sub.err.device": "Napisy: brak urządzenia odtwarzania do nasłuchu",
		"sub.err.lost": "Napisy zatrzymane: silnik rozpoznawania raz po raz padał",
		"app.name": "{app}", "already.running": "Aplikacja już działa (ikona w zasobniku).",
		"err.title": "{app} — błąd", "cfg.err.title": "{app} — błąd konfiguracji",
		"err.details": "\n\nSzczegóły w {log}", "err.hook": "Błąd hooka klawiatury: %s",
		"err.mic": "Mikrofon: %s", "err.hotkey.cfg": "Skrót w config.json: %s",
		"err.model.notfound": "Nie znaleziono modelu: %s\nZbuduj projekt (.\\build.ps1) lub popraw \"model\" w config.json",
		"err.server.repeat":  "whisper-server ciągle się zawiesza — zobacz {log}",
		"err.server.dead":    "Serwer %s nie odpowiada (server_url/server_autostart w config.json)",
		"err.server.timeout": "whisper-server nie odpowiedział w ciągu %s",
		"err.server.start":   "whisper-server zakończył się przy starcie (zobacz log)",
		"err.srv.noaddr":    "zdalny serwer rozpoznawania nie jest skonfigurowany — podaj adres w ustawieniach",
		"err.webview":        "Okno ustawień wymaga Microsoft WebView2 Runtime (zawarty w Windows 11).\nZainstaluj go lub edytuj config.json ręcznie.",
		"status.loading":     "Ładowanie modelu…", "status.ready": "Gotowy — przytrzymaj %s i mów",
		"status.recording": "Nagrywanie…", "status.transcribing": "Rozpoznawanie…", "status.disabled": "Wyłączone",
		"status.server.restart": "Serwer padł, restart…", "status.cfg.err": "Błąd w config.json (zobacz log)",
		"menu.settings": "Ustawienia…", "menu.enable": "Włącz", "menu.disable": "Wyłącz",
		"menu.open.config": "Otwórz config.json", "menu.open.log": "Otwórz log",
		"menu.about": "O programie", "menu.quit": "Zakończ",
		"err.port.busy": "Port %d jest zajęty przez inny program. Zmień port w ustawieniach.",
		"ov.speak": "Mów…", "ov.transcribing": "Rozpoznawanie", "ov.asking": "Czekam na odpowiedź", "ov.inserted": "Wstawiono: %d znaków", "ov.left": "zostało %d s", "ov.esc": "1…9 · Enter · Esc anuluje", "err.net.dns": "Brak połączenia z %s — sprawdź internet", "err.net.timeout": "Serwer nie odpowiedział na czas — spróbuj ponownie", "err.net.down": "Nie udało się połączyć — sprawdź internet", "err.net.cert": "Połączenie nie jest bezpieczne — sprawdź datę i antywirus", "err.answer": "Serwer odpowiedział niezrozumiale — spróbuj później", "err.file.missing": "Nie znaleziono pliku", "err.file.denied": "Brak dostępu do pliku — zamknij program, który go trzyma", "err.disk.full": "Brak miejsca na dysku", "err.cancelled": "Anulowano", "err.generic": "Nie udało się — szczegóły w dzienniku", "err.server.launch": "Nie udało się uruchomić %s — sprawdź ścieżkę serwera w sekcji System",
		"ov.err.recognize": "Błąd rozpoznawania (zobacz log)", "ov.err.paste": "Nie wklejono — tekst jest w ostatnim wyniku",
		"ov.moved":  "Okno się zmieniło — tekst jest w schowku",
		"copy.ok":   "Skopiowano",
		"copy.none": "Nie ma czego kopiować",
		"copy.fail": "Nie udało się skopiować: %s",
		"mic.busy":  "Trwa dyktowanie, teraz nie można sprawdzić", "mic.check.ok": "Brzmi dobrze: szczyt %.0f dB, mowa w %.0f%% nagrania",
		"mic.check.quiet": "Za cicho: szczyt %.0f dB — podnieś poziom mikrofonu w Windows albo usiądź bliżej", "mic.check.clipped": "Przesterowanie: obcięto %.1f%% próbek — zmniejsz poziom mikrofonu", "mic.check.silent": "Nie słychać mowy — sprawdź, czy wybrany jest właściwy mikrofon i czy nie jest wyciszony",
		"ov.quiet": "Za cicho, prawie nic nie było słychać", "ov.clipped": "Przesterowanie — dźwięk został obcięty",
		"ov.cmd.cancelled": "Anulowano głosem",
		"ov.undo.done": "Usunięto: %d znaków", "ov.undo.none": "Nie ma czego usunąć", "ov.undo.typed": "Nie usunięto: od tamtej pory coś wpisano lub kliknięto",
		"ov.undo.window": "Nie usunięto: inne okno", "ov.undo.sent": "Nie usunięto: już wysłano Enterem", "ov.undo.old": "Nie usunięto: wstawiono zbyt dawno",
		"ov.undo.breaks": "Nie usunięto: tekst miał złamania wiersza", "ov.undo.long": "Nie usunięto: tekst jest za długi", "ov.undo.moved": "Usuwanie przerwane: okno się zmieniło",
		"ov.shape.next": "Następna fraza: %s", "cmd.heading": "nagłówek", "cmd.list": "lista", "cmd.capital": "wielka litera", "cmd.quotes": "w cudzysłowie", "cmd.nostop": "bez kropki",
		"ov.silence":       "Cisza — nic nie rozpoznano", "ov.server.loading": "Serwer wciąż się ładuje",
		"ov.stop.silence":  "Zatrzymano po ciszy",
		"ov.tooshort":  "Za krótko — przytrzymaj klawisze dłużej",
		"ov.cancelled": "Anulowano", "ov.editing": "Edycja: %s", "ov.translating": "Tłumaczenie",
		"ov.llm.needed": "Ten język wymaga modułu LLM", "td.title": "Tłumacz na:", "td.plain": "Przetłumacz na język źródłowy",
		"cap.title": "{app} — skrót", "cap.prompt": "Naciśnij nową kombinację\n\nobecna: %s   ·   Esc — anuluj",
		"cap.selected": "Wybrano: %s", "cap.cancelled": "Anulowano", "hk.taken": "%s jest zajęty przez Windows: %s. Dyktowanie może się nie zacząć", "hk.lock": "blokada komputera", "hk.desktop": "pokaż pulpit", "hk.explorer": "eksplorator plików", "hk.run": "okno Uruchom", "hk.settings": "ustawienia Windows", "hk.search": "wyszukiwanie", "hk.center": "centrum powiadomień", "hk.menu": "menu zaawansowane", "hk.clipboard": "historia schowka", "hk.gamebar": "pasek gier", "hk.voice": "pisanie głosem Windows", "hk.project": "projektowanie obrazu", "hk.tasks": "widok zadań", "hk.layout": "zmiana układu klawiatury", "hk.newdesktop": "nowy pulpit", "hk.closedesktop": "zamknięcie pulpitu", "hk.snip": "narzędzie wycinania", "hk.switch": "przełączanie okien", "hk.close": "zamknięcie okna", "hk.cycle": "przeglądanie okien", "hk.start": "menu Start", "hk.taskmgr": "menedżer zadań", "hk.secure": "ekran zabezpieczeń",
		"model.switching": "Zmiana modelu — restart…", "model.del.active": "Nie można usunąć aktywnego modelu",
		"model.del.ok":   "Model usunięty",
		"pack.del.ok": "Pakiet językowy usunięty",
		"pack.kept": "Para zniknęła z listy, ale jej pakiet został: potrzebuje go inna para",
		"about.text":     "{app} %s\n\nGłos → tekst w pozycji kursora.\nUstaw kursor, przytrzymaj %s, mów, puść — tekst zostanie wstawiony.\n\nRozpoznawanie: whisper.cpp, w pełni lokalnie i offline.\nModel: %s (język: %s)\n\nUstawienia: kliknij ikonę lub config.json.\nLogi: {log} (maks. ~2 MB).",
		"status.nomodel": "Nie pobrano żadnego modelu — wybierz go w ustawieniach",
		"tf.title": "%s nie tłumaczy. Przetłumaczyć mimo to?",
		"tf.yes": "Tak, przez %s",
		"tf.no": "Jak rozpoznano",
		"hk.lone": "%s to pojedynczy klawisz: dopóki jest skrótem, nie da się go normalnie wpisać",
		"snd.ok": "poziom w porządku",
		"snd.quiet": "cicho — mów bliżej mikrofonu",
		"snd.clipped": "za głośno, dźwięk się przesterował",
		"snd.silent": "cisza w nagraniu",
		"status.parked": "Modele wyładowane — następne dyktowanie wczyta je ponownie",
		"status.nomodel.lang": "Dla języka %s model %s nie jest zainstalowany — otwórz „Języki”",
		"menu.lastcopy":  "Kopiuj ostatni wynik",
		"ov.copied":      "Skopiowano do schowka", "ov.kept": "Anulowano — tekst został w ostatnim wyniku",
		"ov.llm.skipped": "Wstawiono bez profilu „%s”",
		"fd.title":       "Zmieniło się okno — wstawić?", "fd.here": "Wstaw tutaj", "fd.copy": "Kopiuj",
		"fd.keep":            "Zachowaj",
		"ov.err.mic":         "Mikrofon niedostępny — sprawdź urządzenie w ustawieniach",
		"ov.notranslate":     "Aktywny model nie tłumaczy — wstawiono tak, jak rozpoznano",
		"ov.engine.fallback": "Drugi silnik nie wystartował — zostaje bieżący",
		"route.speech":       "Mowa w %s", "route.other": "Inne języki", "route.translate": "Tłumaczenie",
		"route.lang.auto":    "dowolny język",
		"route.why.language": "tu dokładniej, ze znakami", "route.why.otherlang": "99 języków",
		"route.why.translate": "tylko Whisper tłumaczy", "route.why.notinstalled": "model rosyjski nie jest zainstalowany",
		"route.why.unknownlang": "nie ustawiono języka — rozpozna go tylko Whisper", "route.why.forced": "wymuszone w config.json",
		"status.line": "Gotowe · %s · %.1f GB wolnych", "state.ram.free": "%d MB wolnych",
		"ago.now": "przed chwilą", "ago.min": "%d min temu", "ago.hour": "%d godz. temu",
		"chars": "%d znaków", "inserted.into": "wstawiono do %s",
		"punct.prompt":         "Dodaj znaki interpunkcyjne i wielkie litery. Nie zmieniaj słów, nie tłumacz, nic nie dopisuj. Zwróć tylko poprawiony tekst.",
		"err.sherpa.notfound":  "nie znaleziono rozpoznawania sherpa: %s",
		"err.sherpa.start":     "sherpa-server zakończył się przy starcie (zobacz dziennik)",
		"err.sherpa.translate": "ten model nie umie tłumaczyć",
		"err.sherpa.model":     "Nie znaleziono pliku modelu: %s — pobierz go w ustawieniach albo popraw sherpa_model w config.json",
		"err.hotkey.dup":       "Skrót „%s” jest przypisany dwa razy — skróty muszą być unikalne",
		"cfg.err.recovered":    "config.json jest uszkodzony (%s).\nPlik zapisano jako %s, a ustawienia wróciły do domyślnych.",
		"err.disk.space":       "mało miejsca na dysku: %d MB wolnych, potrzeba ~%d MB",
		"err.model.dir":       "nie udało się utworzyć folderu %s — sprawdź uprawnienia",
		"err.save":             "ustawienia nie zapisane: %s — zostają poprzednie",
		"err.port":             "port %d się nie nadaje: wybierz numer od 1024 do 65535",
		"err.nolangs":          "zostaw przynajmniej jeden język do pytania o tłumaczenie",
		"ov.mic.lost":          "Mikrofon odłączony — nagranie przerwane",
		"err.hash":             "pobrany plik jest uszkodzony — spróbuj ponownie",
		"models.check.ok":      "Sprawdzone modele: %d — wszystkie pliki są całe",
		"models.check.none":    "Nie ma czego sprawdzać — żaden zainstalowany model nie ma wzorcowego skrótu",
		"models.check.bad":     "Uszkodzone pliki: %s — pobierz model ponownie",
		"hist.insert.gone":     "nie znaleziono wpisu",
		"ov.aim": "Kliknij pole, w które wkleić · Esc anuluje",
		"hist.aim.armed": "kliknij pole, w które wkleić",
		"hist.aim.busy": "już czekam na kliknięcie",
		"hist.aim.off": "wklejanie anulowane",
		"hist.insert.nowin":    "nie ma gdzie wkleić — tekst jest w schowku",
		"hist.insert.ok":       "wklejono w „%s”",
		"lists.bad":            "ten plik nie pasuje",
		"lists.saved":          "zapisano w %s",
		"lists.added":          "dodano: %d, pominięto: %d",
		"lists.save.title":     "Gdzie zapisać listy",
		"lists.open.title":     "Który plik wczytać",
		"un.title":             "{app} — Odinstalowanie", "un.confirm": "Usunąć {app} z tego komputera?",
		"un.data": "Usunąć także ustawienia, pobrane modele i transkrypcje napisów?", "un.done": "{app} został usunięty.",
		"srv.restarting": "Ponowne uruchamianie rozpoznawania z nowymi ustawieniami…",
	}

	settingsStrings["de"] = map[string]string{
		"S_SUBS_ON": "Untertitel laufen",
		"S_SUBS_HERO_HINT": "starten — Gespräch oder Video wird zu Text auf dem Bildschirm",
		"S_SUBS_HERO_START": "Manuell starten",
		"S_SUBS_HERO_STOP": "Beenden",
		"S_UPDATED_TO": "Auf Version %s aktualisiert",
		"S_SUBS_HERO_LIVE": "%s · Wörter schon beim Sprechen",
		"S_SUBS_HERO_PHRASES": "%s · Text nach jedem Satz",
		"S_NAV_SUBS": "Untertitel & Übersetzung",
		"S_SUBS_HINT": "Die App schreibt mit, was der Computer abspielt – ein Gespräch, ein Video – und zeigt die Worte in einem Fenster über allen anderen.",
		"S_SUBS_NOTICE": "Ihre Gesprächspartner sollten wissen, dass ihre Worte mitgeschrieben werden.",
		"S_SUBS_START": "Untertitel starten",
		"S_SUBS_STOP": "Untertitel beenden",
		"S_SUBS_OFF": "Untertitel sind aus",
		"S_SUBS_LOADING": "%s wird geladen…",
		"S_SUBS_LISTEN_LIVE": "Höre auf den Ton des Computers · %s, Wörter schon beim Sprechen",
		"S_SUBS_LISTEN_PHRASES": "Höre auf den Ton des Computers · %s, Text nach jedem Satz",
		"S_SUBS_RESTARTING": "Die Erkennung startet neu…",
		"S_SUBS_LANG": "Sprache der Rede",
		"S_SUBS_LANG_SUB": "Die Sprache dessen, was Sie hören, getrennt von der Diktiersprache",
		"S_SUBS_M_LIVE": "%s schreibt mit: Die Wörter erscheinen schon beim Sprechen.",
		"S_SUBS_M_PHRASES": "%s schreibt mit: Der Text erscheint, nachdem ein Satz zu Ende ist.",
		"S_SUBS_M_ABSENT": "Für diese Sprache ist %s gewählt, aber nicht installiert.",
		"S_SUBS_M_WHISPER": "%s ist ein Whisper-Modell: Auf dem Prozessor braucht es viele Sekunden pro Satz, der Text hinkt der Rede deutlich hinterher. Für Untertitel passt ein Streaming-Modell oder ein schnelles Modell besser.",
		"S_SUBS_GO_MODELS": "„Sprachen“ öffnen",
		"S_SUBS_REMOTE": "Die Erkennung läuft auf einem anderen Rechner: Jeder Satz wird an diesen Server gesendet.",
		"S_SUBS_TR": "Übersetzung",
		"S_SUBS_TR_ONLY_SUB": "das Gehörte ist ausgeblendet, das Fenster teilt sich nicht",
		"S_SUBS_FPK_ABSENT": "Nicht heruntergeladen",
		"S_SUBS_TR_LANG": "Sprache der Übersetzung",
		"S_SUBS_SENT": "Ganze Sätze übersetzen",
		"S_SUBS_SENT_SUB": "ein Modell erkennt am Sinn, wo ein Satz endet, und er wird als Ganzes übersetzt; die Übersetzung kommt etwas später",
		"S_SUBS_SENT_NONE": "Dafür gibt es noch kein Modell.",
		"S_PUNCT_FOR": "für Untertitel: erkennt das Satzende",
		"S_PUNCT_USED": "wird für Untertitel genutzt: erkennt das Satzende",
		"S_PUNCT_TIP": "ein Interpunktionsmodell auf dem Prozessor: erkennt am Sinn, wo ein Satz endet, in 89 Sprachen",
		"S_PUNCT_DEL_USED": "Das Modell „%s“ %s. Löschen? Die Untertitel werden dann wieder nach Sprechpausen übersetzt.",
		"S_SUBS_TR_MISS_MODEL_GET": "„Hochwertig“ ist gewählt, aber das Übersetzungsmodell wird noch heruntergeladen, daher wird der Text vorerst so gezeigt, wie er gehört wurde.",
		"S_SUBS_TR_MISS_PACK_GET": "„Schnell“ ist gewählt, aber das Sprachpaket %s wird noch heruntergeladen, daher wird der Text vorerst so gezeigt, wie er gehört wurde.",
		"S_SUBS_TR_MISS_PACKS": "„Schnell“ ist gewählt, aber für diese Sprache der Übersetzung gibt es kein einziges Sprachpaket, daher wird der Text so gezeigt, wie er gehört wurde.",
		"S_SUBS_TR_MISS_PACKS_GET": "„Schnell“ ist gewählt, aber das Sprachpaket wird noch heruntergeladen, daher wird der Text vorerst so gezeigt, wie er gehört wurde.",
		"S_SUBS_Q_HINT": "ein Modell auf der Grafikkarte: die Übersetzung kommt Satzteil für Satzteil, einen Moment nach der Sprache",
		"S_SUBS_F_HINT": "eine leichte Engine, die ohne Grafikkarte läuft: sie übersetzt einen Satzteil in wenigen Hundertstelsekunden und wörtlicher als das Modell",
		"S_SUBS_F_USED": "Belegt",
		"S_SUBS_F_NONE": "keine",
		"S_SUBS_F_GETTING": "wird heruntergeladen… %s %",
		"S_SUBS_F_AUTO": "Die Sprache wird an den ersten Wörtern erkannt; übersetzt wird Sprache, für die es ein Paket gibt.",
		"S_SUBS_F_TWO": "%s wird in zwei Schritten übersetzt: zuerst ins Englische, dann ins %s.",
		"S_SUBS_F_TO_DE": "Deutsche",
		"S_SUBS_F_TO_ES": "Spanische",
		"S_SUBS_F_TO_FR": "Französische",
		"S_SUBS_F_TO_IT": "Italienische",
		"S_SUBS_F_TO_PL": "Polnische",
		"S_SUBS_F_TO_UK": "Ukrainische",
		"S_SUBS_F_TO_RU": "Russische",
		"S_SUBS_F_ADD": "Paket hinzufügen",
		"S_SUBS_ADD_TITLE": "Sprachpaket hinzufügen",
		"S_SUBS_ADD_HAVE": "schon heruntergeladen",
		"S_SUBS_ADD_HINT": "Die leichte Engine hat Pakete nur von und nach Englisch. Andere Paare werden in zwei Schritten übersetzt — erst ins Englische, dann von dort weiter — und brauchen beide Pakete.",
		"S_SUBS_PACK_DLG": "Sprachpaket herunterladen",
		"S_SUBS_PACK_ASK": "Das Sprachpaket „%s“ ist nicht geladen (%s). Jetzt laden?",
		"S_SUBS_API_HINT": "Ein externer Server übersetzt die Untertitel: OpenAI, Groq, eigenes vLLM — alles mit kompatibler API. Es ist derselbe Server wie für die Nachbearbeitung: Ändern Sie ihn hier, ändert er sich auch dort.",
		"S_SUBS_API_NONE": "nicht eingerichtet",
		"S_SUBS_API_WARN": "⚠ Der erkannte Text der Untertitel geht an diese Adresse. Ton verlässt den Rechner nie. Der Schlüssel liegt verschlüsselt.",
		"S_SUBS_API_CLEAR_MORE": "Die Untertitel bleiben ohne Übersetzung, bis Sie einen anderen Übersetzer wählen.",
		"S_SUBS_ROWS_SUB": "mit Übersetzung — in jedem Teil des Fensters",
		"S_SUBS_ROWS_SUB_COLS": "mit Übersetzung in zwei Spalten — doppelt so viele: die Zeilen sind dort halb so lang",
		"S_SUBS_LAYOUT": "Anordnung",
		"S_SUBS_LAYOUT_ROWS": "in zwei Zeilen",
		"S_SUBS_LAYOUT_COLS": "in zwei Spalten",
		"S_SUBS_LAYOUT_ONLY": "nur Übersetzung",
		"S_SUBS_ROWS_SUB_ONLY": "das Fenster teilt sich nicht: so viele Zeilen im ganzen Fenster",
		"S_SUBS_LAYOUT_TIP": "die Grenze zwischen den Teilen lässt sich mit der Maus ziehen",
		"S_SUBS_TR_SAME": "Die Übersetzungssprache ist dieselbe wie die Sprache der Rede: Es gibt nichts zu übersetzen.",
		"S_SUBS_WHO_QUALITY": "Hochwertig",
		"S_SUBS_WHO_TITLE": "Übersetzer",
		"S_LISTEN_TITLE": "Was die Untertitel hören",
		"S_LISTEN_LEAD": "Die Untertitel hören den gesamten Ton des Computers oder nur die gewählten Programme – etwa nur das Gespräch, ohne Musik und Benachrichtigungen.",
		"S_LISTEN_ALL": "Gesamter Ton des Computers",
		"S_LISTEN_ALL_HINT": "alles, was der Computer abspielt: Anrufe, Videos, Musik, Benachrichtigungen",
		"S_LISTEN_APPS": "Gewählte Programme",
		"S_LISTEN_APPS_HINT": "nur, was die unten eingeschalteten Programme abspielen",
		"S_LISTEN_HEAD": "Programme mit Ton",
		"S_LISTEN_REFRESH": "Aktualisieren",
		"S_LISTEN_PLAY": "spielt Ton ab",
		"S_LISTEN_QUIET": "still",
		"S_LISTEN_GONE": "nicht gestartet",
		"S_LISTEN_WHOLE": "Gewählt wird immer das ganze Programm: Browser-Tabs lassen sich nicht trennen.",
		"S_LISTEN_EMPTY": "Gerade spielt kein Programm Ton ab. Starten Sie den Ton im gewünschten Programm und klicken Sie auf „Aktualisieren“.",
		"S_LISTEN_WAIT": "Die Untertitel hören zu, sobald eines der gewählten Programme Ton abspielt.",
		"S_LISTEN_NONE": "Schalten Sie mindestens ein Programm ein, sonst haben die Untertitel nichts zu hören.",
		"S_LISTEN_CANT": "Windows gibt auf diesem Computer den Ton einzelner Programme nicht heraus. Die Untertitel hören den gesamten Ton.",
		"S_LISTEN_MIC": "Auch mein Mikrofon hören",
		"S_LISTEN_MIC_SUB": "Ihre Stimme kommt auch in Untertitel und Übersetzung; nutzen Sie Kopfhörer, sonst hört das Mikrofon die anderen ein zweites Mal",
		"S_LISTEN_ON": "hören %s",
		"S_LISTEN_ON_ALL": "hören den gesamten Ton des Computers und das Mikrofon",
		"S_LISTEN_OFF": "starten — Sprache aus %s wird zu Text auf dem Bildschirm",
		"S_LISTEN_OFF_ALL": "starten — Ton des Computers und Mikrofon werden zu Text auf dem Bildschirm",
		"S_LISTEN_OFF_NONE": "Programme im Tab „%s“ einschalten — die Untertitel hören dann nur diese",
		"S_LISTEN_WAIT1": "warten auf %s: das Programm spielt noch keinen Ton ab",
		"S_LISTEN_WAITN": "warten auf %s: noch spielt keines Ton ab",
		"S_LISTEN_WAIT0": "warten: schalten Sie im Tab „%s“ mindestens ein Programm ein",
		"S_LISTEN_STATE1": "Die Untertitel warten auf %s: das Programm spielt noch keinen Ton ab",
		"S_LISTEN_STATEN": "Die Untertitel warten auf %s: noch spielt keines Ton ab",
		"S_LISTEN_STATE0": "Die Untertitel warten: schalten Sie unten mindestens ein Programm ein",
		"S_LISTEN_AND": " und ",
		"S_LISTEN_SEP": ", ",
		"S_LISTEN_MORE_ON": "one:%d weiteres Programm|other:%d weitere Programme",
		"S_LISTEN_MORE_OFF": "one:%d weiterem Programm|other:%d weiteren Programmen",
		"S_LISTEN_MORE_WAIT": "one:%d weiteres Programm|other:%d weitere Programme",
		"S_LISTEN_MIC_ON": "das Mikrofon",
		"S_LISTEN_MIC_OFF": "dem Mikrofon",
		"S_LISTEN_MICQ1": "hören das Mikrofon; %s spielt noch keinen Ton ab",
		"S_LISTEN_MICQN": "hören das Mikrofon; die gewählten Programme spielen noch keinen Ton ab",
		"S_LISTEN_MICQ0": "hören das Mikrofon; keine Programme gewählt",
		"S_SUBS_WHO_SERVER": "Externer Server",
		"S_SUBS_TRM_CHECKING": "Die Datei wird geprüft…",
		"S_SUBS_TRM_READY": "Bereit",
		"S_SUBS_TRM_RUNNING": "Bereit, auf der Grafikkarte geladen",
		"S_SUBS_TRM_BAD": "Die Datei im Ordner models ist beschädigt oder unvollständig",
		"S_SUBS_TRM_ERR": "Nicht heruntergeladen: %s",
		"S_SUBS_TRM_SMALL": "Auf diesem Computer läuft es nicht: Nötig ist eine Grafikkarte ab %s GB eigenem Speicher, Ihre hat %s GB.",
		"S_SUBS_TRM_INTEGRATED": "Auf diesem Computer läuft es nicht: Es gibt nur integrierte Grafik, die sich den Speicher mit dem Computer teilt.",
		"S_SUBS_TRM_NOCARD": "Auf diesem Computer läuft es nicht: Windows meldet keine Grafikkarte.",
		"S_SUBS_TRM_UNKNOWN": "Auf diesem Computer läuft es nicht: Diese Windows-Version beschreibt ihre Grafikkarte nicht.",
		"S_SUBS_TRM_DOWN": "Nicht gestartet: %s",
		"S_SUBS_TRM_DEL_SURE": "Löschen?",
		"S_SUBS_TRM_W_VULKAN": "der Grafiktreiber bietet kein Vulkan",
		"S_SUBS_TRM_W_DEVICE": "die Engine sieht diese Grafikkarte nicht",
		"S_SUBS_TRM_W_MEMORY": "auf der Grafikkarte ist nicht genug Speicher frei",
		"S_SUBS_TRM_W_CRASH": "die Engine hat beim Laden aufgehört",
		"S_SUBS_TRM_W_TIMEOUT": "die Engine hat nicht rechtzeitig geantwortet",
		"S_SUBS_TRM_W_PORT": "ihr Port ist von einem anderen Programm belegt",
		"S_SUBS_TRM_W_EXE": "llama-server-gpu.exe fehlt neben dem Programm",
		"S_NAV_MEET": "Zusammenfassungen",
		"S_MEET_HINT": "zu Gesprächen von mehr als einer Minute, die die Untertitel in eine Datei geschrieben haben",
		"S_MEET_FIND": "Zusammenfassung finden…",
		"S_MEET_EMPTY": "Hier erscheinen die Gespräche, die die Untertitel in eine Datei schreiben.",
		"S_MEET_SUM": "Zusammenfassung",
		"S_MEET_AUTO": "Zusammenfassung gleich nach der Besprechung schreiben",
		"S_MEET_AUTO_SUB": "sobald Sie die Untertitel stoppen, wenn das Gespräch länger als fünf Minuten gedauert hat",
		"S_MEET_LANG": "Sprache der Zusammenfassung",
		"S_MEET_WHO": "Die Zusammenfassung schreibt %s, dasselbe Modell, das die Untertitel übersetzt. Das Gespräch bleibt auf diesem Computer.",
		"S_MEET_WHO_ONLY": "Die Zusammenfassung schreibt %s. Das Gespräch bleibt auf diesem Computer.",
		"S_MEET_WHO_SERVER": "Die Zusammenfassung schreibt Ihr Server, derselbe, der die Untertitel übersetzt. Der Text des Gesprächs wird an ihn gesendet.",
		"S_MEET_NEED": "Für die Zusammenfassung wird das Modell %s gebraucht, %s.",
		"S_MEET_GETTING": "%s wird heruntergeladen · %s",
		"S_MEET_NOCARD": "Für die Zusammenfassung wird eine Grafikkarte mit 4 GB Speicher gebraucht, und dieser Computer hat keine.",
		"S_MEET_NOSAVE": "Die Mitschrift wird nicht gespeichert, hier kommen keine neuen Besprechungen hinzu.",
		"S_MEET_SAVE_ON": "Speichern einschalten",
		"S_MEET_MAKE": "Zusammenfassung schreiben",
		"S_MEET_RETRY": "Noch einmal versuchen",
		"S_MEET_REDO": "Neu schreiben",
		"S_MEET_DEL": "Besprechung löschen",
		"S_MEET_BACK": "Alle Zusammenfassungen",
		"S_MEET_STOP": "Stoppen",
		"S_MEET_FILE": "Datei mit der Mitschrift öffnen",
		"S_MEET_PLACE": "Diese Stelle im Gespräch zeigen",
		"S_MEET_ST_QUEUE": "wartet, bis sie an der Reihe ist…",
		"S_MEET_ST_SUBS": "wartet auf das Ende der Untertitel…",
		"S_MEET_ST_MODEL": "wartet auf das Modell…",
		"S_MEET_ST_LOAD": "lädt das Modell…",
		"S_MEET_ST_READ": "liest das Gespräch…",
		"S_MEET_ST_WRITE": "schreibt die Zusammenfassung…",
		"S_MEET_ST_READ_N": "liest das Gespräch, Teil %s von %s…",
		"S_MEET_ST_WRITE_N": "schreibt die Zusammenfassung, Teil %s von %s…",
		"S_MEET_BRIEF": "Kurz gesagt",
		"S_MEET_DECIDED": "Beschlossen",
		"S_MEET_TODO": "Zu erledigen",
		"S_MEET_OPEN": "Offene Fragen",
		"S_MEET_TOPICS": "Worüber gesprochen wurde",
		"S_MEET_N_DECIDED": "beschlossen %s",
		"S_MEET_N_TODO": "zu erledigen %s",
		"S_MEET_N_OPEN": "Fragen %s",
		"S_MEET_TALK": "Gespräch",
		"S_MEET_TR": "Übersetzung",
		"S_MEET_ORIG": "Original",
		"S_MEET_NONE": "Noch keine Zusammenfassung",
		"S_MEET_DEL_ASK": "Besprechung „%s“ löschen? Die Mitschrift und alles, was dazu gehört, kommen in den Windows-Papierkorb.",
		"S_MEET_DEL_GONE": "Besprechung „%s“ löschen? Die Mitschrift und alles, was dazu gehört, werden endgültig gelöscht: Dieses Laufwerk hat keinen Papierkorb.",
		"S_MEET_DEL_TITLE": "Besprechung löschen",
		"S_MEET_BUSY": "Diese Besprechung lässt sich gerade nicht löschen, ihre Zusammenfassung wird noch geschrieben.",
		"S_MEET_ERR": "Die Zusammenfassung ist nicht gelungen: %s.",
		"S_MEET_W_EMPTY": "das Modell hat eine leere Antwort geliefert",
		"S_MEET_W_FILE": "die Datei wurde nicht geschrieben",
		"S_MEET_W_WINDOW": "das Kontextfenster des Modells auf Ihrem Server ist zu klein für dieses Gespräch",
		"S_MEET_W_NOSERVER": "der Server hat nicht geantwortet",
		"S_MEET_W_SERVER": "der Server hat mit einem Fehler geantwortet (%s)",
		"S_SUBS_TRM_DL": "Herunterladen",
		"S_SUBS_TRM_CANCEL": "Abbrechen",
		"S_SUBS_TRM_DEL": "Löschen",
		"S_SUBS_TRM_TERMS": "Nutzungsbedingungen des Modells",
		"S_SUBS_Q_AUTO": "Das Thema des Gesprächs und seine Fachbegriffe erkennt der Übersetzer selbst – aus dem, was schon gesagt wurde.",
		"S_TRM_F_G4": "genauer bei Fachbegriffen",
		"S_TRM_F_G3": "das bisherige Modell",
		"S_TRM_F_TG": "der flüssigste Text; berücksichtigt das Gesprächsthema nicht",
		"S_TRM_F_EU": "europäische Sprachen; braucht eine Grafikkarte ab 8 GB",
		"S_TRM_OWN_TIP": "die Datei %s aus dem Ordner models",
		"S_TRM_OWN_WARN": "nicht geprüft: die Übersetzung klappt vielleicht nicht",
		"S_TRM_NOFIT": "passt nicht: nötig ist eine Grafikkarte ab %s GB, Ihre hat %s GB",
		"S_TRM_VRAM": "Grafikspeicher: %s GB",
		"S_TRM_NOTOPIC": "berücksichtigt das Gesprächsthema nicht",
		"S_TRM_DISK": "%s auf der Festplatte",
		"S_TRM_NONE": "Noch kein Übersetzungsmodell.",
		"S_TRM_GET": "%s herunterladen · %s",
		"S_TRM_LIB_TIP": "ein Übersetzungsmodell auf der Grafikkarte: %s",
		"S_TRM_LIB_FOR": "zum Übersetzen der Untertitel: %s",
		"S_TRM_REC": "empfohlen",
		"S_TRM_FITS": "passt auf die Grafikkarte",
		"S_SUBS_TR_MISS_CARD": "„Hochwertig“ ist gewählt, aber die Grafikkarte dieses Computers passt nicht, daher wird der Text so gezeigt, wie er gehört wurde.",
		"S_SUBS_TR_MISS_MODEL": "„Hochwertig“ ist gewählt, aber das Übersetzungsmodell ist nicht heruntergeladen, daher wird der Text so gezeigt, wie er gehört wurde.",
		"S_SUBS_TR_MISS_START": "„Hochwertig“ ist gewählt, aber das Übersetzungsmodell ist auf der Grafikkarte nicht gestartet, daher wird der Text bis zum nächsten Start der Untertitel so gezeigt, wie er gehört wurde.",
		"S_SUBS_TR_MISS_SERVER": "„Externer Server“ ist gewählt, aber er ist nicht eingerichtet, daher wird der Text so gezeigt, wie er gehört wurde.",
		"S_SUBS_WHO_FAST": "Schnell",
		"S_SUBS_FPK": "Sprachpakete",
		"S_SUBS_FPK_CHECKING": "Die Dateien werden geprüft…",
		"S_SUBS_FPK_BAD": "Eine Datei des Pakets ist beschädigt oder unvollständig",
		"S_SUBS_FPK_ERR": "Nicht heruntergeladen: %s",
		"S_SUBS_FPK_EXE": "fast-translator.exe fehlt neben dem Programm",
		"S_SUBS_TR_MISS_PACK": "„Schnell“ ist gewählt, aber das Sprachpaket %s ist nicht heruntergeladen, daher wird der Text so gezeigt, wie er gehört wurde.",
		"S_SUBS_TR_MISS_LANG": "„Schnell“ ist gewählt, aber die Sprache der Rede ließ sich an den Wörtern nicht erkennen, daher wird der Text bis zum nächsten Start der Untertitel so gezeigt, wie er gehört wurde.",
		"S_SUBS_TR_MISS_FAST": "„Schnell“ ist gewählt, aber die leichte Übersetzungs-Engine ist nicht gestartet, daher wird der Text bis zum nächsten Start der Untertitel so gezeigt, wie er gehört wurde.",
		"S_SUBS_KEY": "Tastenkürzel",
		"S_SUBS_KEY_SUB": "Startet und beendet die Untertitel aus jedem Fenster",
		"S_SUBS_SAVE": "Mitschrift speichern",
		"S_SUBS_SAVE_SUB": "Eine Textdatei pro Durchlauf im Ordner transcripts neben dem Programm, bei eingeschalteter Übersetzung eine zweite mit der Übersetzung",
		"S_SUBS_FOLDER": "Ordner der Mitschriften",
		"S_SUBS_WINDOW": "Untertitelfenster",
		"S_SUBS_ROWS": "Textzeilen",
		"S_SUBS_SIZE": "Textgröße",
		"S_SUBS_SIZE_S": "Klein",
		"S_SUBS_SIZE_M": "Mittel",
		"S_SUBS_SIZE_L": "Groß",
		"S_SUBS_BOX": "Fenstergröße",
		"S_SUBS_BOX_SUB": "ziehen Sie Ränder und Ecken des Fensters mit der Maus; die Größe wird für jede Bildschirmauflösung gemerkt, „Textzeilen“ gilt, solange es keine gibt",
		"S_SUBS_BOX_BTN": "Größe zurücksetzen",
		"S_SUBS_BOX_DONE": "Das Fenster kehrt zur Standardgröße zurück",
		"S_SUBS_FREE": "Eigener Platz",
		"S_SUBS_FREE_SUB": "das Fenster lässt sich überallhin ziehen, der Platz wird für jede Bildschirmauflösung gemerkt",
		"S_SUBS_POS": "Wo das Fenster erscheint",
		"S_SUBS_POS_SCHEME_SUB": "klicken Sie auf den Bildschirm — das Fenster rückt dorthin",
		"S_SUBS_POS_DRAG_SUB": "ziehen Sie die Markierung oder das Fenster selbst — es landet überall",
		"S_SUBS_MON": "Bildschirm",
		"S_SUBS_MON_SUB": "auf welchem Monitor das Untertitelfenster erscheint",
		"S_TITLE": "{app} — Einstellungen", "S_DICT_HINT": "Begriffe, Namen und Abkürzungen, durch Kommas getrennt — ein Hinweis fürs Gehör, keine Befehle. Gilt für Whisper; russische Sprache über GigaAM ignoriert das. Der Standardsatz folgt der Erkennungssprache, bis Sie eigenes eintragen.",
		"S_TR_DEFAULT": "Sprache der Textausgabe ändern", "S_TR_TARGET": "Standardsprache der Textausgabe", "S_TR_ASK": "Nach der Ausgabesprache fragen", "S_TR_ASK_NEVER": "Nicht fragen — sofort übersetzen",
		"S_SRCLANG_SUB": "Sie sprechen sie; sie bestimmt das Erkennungsmodell",
		"S_TR_LANGS_SUB": "diese Sprachen werden beim Einfügen zu Schaltflächen auf der Leiste",
		"S_TR_UNAVAIL": "%s kann nicht übersetzen — der Text bleibt in der Ausgangssprache",
		"S_TR_GET_WHISPER": "%s für die Übersetzung laden (%d MB)",
		"S_TR_STANDIN": "%s kann nicht übersetzen — die Leiste bietet stattdessen %s an",
		"S_TR_LOCK": "%s kann nicht aus der Liste entfernt werden — sie ist die Standardsprache der Textausgabe. Wählen Sie eine andere Standardsprache, dann lässt sich %s ausschließen.",
		"S_TR_LOCK_OK": "Verstanden",
		"S_TR_ONE": "Mehrere Sprachen sind angehakt, aber ohne Nachfrage geht die Übersetzung immer in eine — %s (Standardsprache der Textausgabe). Die übrigen bleiben angehakt, werden aber deaktiviert.",
		"S_TR_NOMODEL": "%s kann nicht übersetzen. Wenn Sie fortfahren, wird die Übersetzung ausgeschaltet und ist nicht verfügbar, solange dieses Modell arbeitet.",
		"S_TR_CONFIRM": "Bestätigen",
		"S_TR_ASK_ALWAYS": "Jedes Mal fragen", "S_TR_ASK_TIMEOUT": "Fragen, mit Timeout", "S_TR_SECONDS": "Timeout, Sek.",
		"S_TR_LANGS": "Sprachen im Dialog",
		"S_LLM_HINT": "Angehakte Profile greifen nacheinander, von oben nach unten, beim normalen Diktat. Nichts angehakt — der Text wird unverändert eingefügt.",
		"S_PROF_ADD": "Hinzufügen", "S_PROF_NAME": "Name", "S_PROF_PROMPT": "Prompt", "S_PROF_TEST": "Test",
		"S_HOTKEY": "Tastenkürzel", "S_CHANGE": "Ändern…", "S_UILANG": "Sprache der Oberfläche", "S_AUTO": "Wie im System",
		"S_SEC_SOUND": "Ton", "S_BEEP": "Tonsignale der Aufnahme", "S_SOUND": "Signalton",
		"S_SND_SPEECH": "Windows-Stimme", "S_SND_CHIME": "Glöckchen", "S_SND_SOFT": "Sanft", "S_SND_MARIMBA": "Marimba",
		"S_SND_BLIP": "Blip", "S_SND_POP": "Pop",
		"S_AUTOENTER": "Enter nach dem Einfügen drücken (Auto-Senden)", "S_RESTORE": "Zwischenablage nach Einfügen wiederherstellen",
		"S_NAV_HISTORY": "Verlauf", "S_HIST_ON": "Verlauf der Diktate führen", "S_HIST_ON_SUB": "nur Text, auf diesem Rechner; Ton wird nie gespeichert",
		"S_HIST_DAYS": "Wie viele Tage aufbewahren", "S_HIST_MAX": "Wie viele Einträge aufbewahren",
		"S_HIST_SKIP": "Aus diesen Programmen nie aufzeichnen", "S_HIST_SKIP_SUB": "durch Komma getrennt: keepass.exe, 1password.exe", "S_SKIP_ADD_DLG": "Programm hinzufügen", "S_SKIP_EDIT_DLG": "Programm bearbeiten", "S_SKIP_NAME": "Programmname", "S_SKIP_NAME_SUB": "Dateiname ohne Pfad: keepass.exe. Ein Stern am Ende erfasst alle Versionen: 1password*", "S_SKIP_OPEN": "Derzeit geöffnete Programme", "S_SKIP_REFRESH": "Liste aktualisieren", "S_SKIP_PICKED": "%d von %d gewählt", "S_SKIP_NONE": "Nichts gewählt", "S_SKIP_EMPTY": "Die Liste ist leer — der Verlauf wird aus allen Programmen geführt", "S_SKIP_ADD_BTN": "Programm hinzufügen", "S_SKIP_HINT": "Was Sie in diese Programme diktieren, landet nicht im Verlauf. Das Einfügen selbst funktioniert wie gewohnt.",
		"S_HIST_LIST": "Einträge", "S_HIST_CLEAR": "Leeren", "S_HIST_TILL": "bis %s", "S_HIST_TILL1": "bis morgen", "S_HIST_TILL_FULL": "Wird am %s gelöscht — Aufbewahrung %s", "S_HIST_LIST_HINT": "Was diktiert wurde: kopieren, in ein beliebiges Fenster einfügen oder löschen.", "S_HIST_COPY": "Kopieren",
		"S_HIST_KEEP": "Wie lange aufbewahren",
		"S_UNIT_MIN": "Minuten",
		"S_UNIT_HOUR": "Stunden",
		"S_UNIT_DAY": "Tage",
		"S_HIST_FIND": "Im Verlauf suchen…", "S_HIST_EMPTY": "Noch kein Verlauf", "S_HIST_ASK": "Den gesamten Diktatverlauf löschen?",
		"S_SEC_CMD": "Sprachbefehle", "S_CMD_HINT": "Gesagtes wird zu einem Zeilenumbruch, einem Zeichen, einem Abbruch, dem Löschen der letzten Einfügung oder einer Form für die Phrase, statt im Text zu landen. Als ganze Wörter erkannt, von oben nach unten angewendet, nach den Ersetzungen; Formbefehle wirken am Ende des Diktats.",
		"S_CMD_ADD": "Befehl hinzufügen", "S_CMD_PRESET": "Übliche hinzufügen", "S_CMD_PH": "die Phrase, die Sie sagen werden",
		"S_CMD_NEWLINE": "Zeilenumbruch", "S_CMD_PARAGRAPH": "neuer Absatz", "S_CMD_TEXT": "Text einfügen", "S_CMD_CANCEL": "Diktat abbrechen",
		"S_CMD_TEXT_PH": "was einfügen", "S_CMD_EMPTY": "Noch keine Befehle", "S_CMD_DEL": "Befehl löschen",
		"S_CMD_P_NEWLINE": "neue Zeile", "S_CMD_P_PARAGRAPH": "neuer Absatz", "S_CMD_P_CANCEL": "abbrechen",
		"S_CMD_UNDO": "letzte Einfügung löschen", "S_CMD_HEADING": "als Überschrift setzen", "S_CMD_LIST": "als Liste setzen",
		"S_CMD_CAPITAL": "großer Anfangsbuchstabe", "S_CMD_QUOTES": "in Anführungszeichen setzen", "S_CMD_NOSTOP": "Schlusspunkt weglassen",
		"S_CMD_HEADING_PH": "Zeichen vor der Überschrift, z. B. #", "S_CMD_LIST_PH": "Wörter vor dem letzten Eintrag, z. B. und", "S_CMD_QUOTES_PH": "öffnendes und schließendes Zeichen, z. B. „“",
		"S_CMD_END_NOTE": "Am Ende des Diktats sagen; allein gesagt, formt der Befehl das nächste.",
		"S_CMD_UNDO_NOTE": "Allein sagen. Löscht die letzte Einfügung, wenn Sie seitdem nichts getippt oder geklickt haben und das Fenster dasselbe ist; Text, der schon dort stand, wird nie angefasst.",
		"S_CMD_P_UNDO": "lösch das", "S_CMD_P_HEADING": "als Überschrift", "S_CMD_P_LIST": "als Liste", "S_CMD_P_CAPITAL": "großgeschrieben",
		"S_CMD_P_QUOTES": "in Anführungszeichen", "S_CMD_P_NOSTOP": "ohne Punkt", "S_CMD_P_AND": "und", "S_CMD_P_MARKS": "„“",
		"S_SEC_REPLACE": "Ersetzungen nach der Erkennung", "S_REPLACE_HINT": "Falsch Gehörtes wird zu dem, was gemeint war — direkt nach der Erkennung, vor den Prompts. Von oben nach unten angewendet.",
		"S_REPL_WHOLE_FULL": "Nur ganze Wörter", "S_REPL_CASE_FULL": "Groß-/Kleinschreibung beachten", "S_CMD_ACTION": "Aktion",
		"S_FM_ADD": "Hinzufügen",
		"S_TIP_REPL_LANG": "Die Regel greift nur, wenn Sie in der gewählten Sprache diktieren. „alle Sprachen“ — sie greift immer.",
		"S_TIP_REPL_CASE": "Groß- und Kleinbuchstaben zählen: „git“ und „Git“ sind verschiedene Wörter. Aus — die Schreibung ist egal.",
		"S_TIP_REPL_WHOLE": "Die Ersetzung greift nur, wenn der Text als eigenes Wort steht. Aus — sie trifft auch innerhalb anderer Wörter.",
		"S_TIP_CMD_ACTION": "Was passiert, wenn Sie die Phrase sagen: Zeilenumbruch, neuer Absatz, eigener Text, Abbruch des Diktats, Löschen der letzten Einfügung oder eine Form für die Phrase — Überschrift, Liste, großer Anfangsbuchstabe, Anführungszeichen oder ohne Schlusspunkt.",
		"S_LIST_FILTER_PH": "suchen…",
		"S_REPL_DEL": "Ersetzung löschen",
		"S_LIST_NOTHING": "Nichts gefunden: „%s“",
		"S_FM_T_REPL_ADD": "Ersetzung hinzufügen", "S_FM_T_REPL_EDIT": "Ersetzung bearbeiten",
		"S_FM_T_CMD_ADD": "Befehl hinzufügen", "S_FM_T_CMD_EDIT": "Befehl bearbeiten",
		"S_MT_DEL": "Modell löschen", "S_MT_DEL_PROMPT": "Prompt löschen", "S_MT_DL": "Modell herunterladen",
		"S_MT_TR_OFF": "Übersetzung ausschalten", "S_MT_TR_ONE": "Übersetzen ohne Nachfrage", "S_MT_TR_LOCK": "Standard-Ausgabesprache",
		"S_MT_REMOTE": "Entfernter Server", "S_MT_POST": "Externer Server", "S_MT_HIST": "Verlauf leeren",
		"S_MT_RESET": "Einstellungen zurücksetzen", "S_MT_EXE": "Server-Pfad",
		"S_DICT_ADD": "Wort hinzufügen", "S_FM_T_DICT_ADD": "Wort hinzufügen", "S_DICT_EMPTY": "Noch keine Wörter",
		"S_DICT_ADD_PH": "ein Wort oder mehrere durch Kommas",
		"S_DICT_NOMODEL": "Das aktuelle Modell %s unterstützt das Wörterbuch nicht — nur Whisper-Modelle lesen es.",
		"S_OV_FREE": "Eigener Platz", "S_OV_FREE_SUB": "die Leiste lässt sich überallhin ziehen",
		"S_OVPOS_DRAG_SUB": "ziehen Sie die Leiste mit der Maus — sie landet überall",
		"S_OVMON_N": "Bildschirm %d",
		"S_POST_ENABLE": "Nachbearbeitung einschalten",
		"S_API_SUM_URL": "Adresse", "S_API_SUM_MODEL": "Modell", "S_API_SUM_KEY": "Schlüssel", "S_API_SUM_TIMEOUT": "Wartezeit",
		"S_API_SUM_STATE": "Status", "S_API_NO_MODEL": "nicht angegeben",
		"S_API_NONE": "nicht eingerichtet — die Nachbearbeitung läuft lokal",
		"S_POSTAPI_SETUP": "Einrichten", "S_API_EDIT": "Ändern", "S_API_KEY_DEL": "Schlüssel löschen", "S_API_DLG": "Externer Server",
		"S_LLM_BLOCK": "Installierte Modelle", "S_LLM_IN_MEM": "im Speicher", "S_LLM_EJECT": "Aus dem Speicher entladen", "S_LLM_FOUND": "%d gefunden", "S_LLM_NOSEARCH": "noch keine Suche", "S_LLM_SEARCH_HINT": "Modellnamen eingeben und „Suchen“ drücken", "S_LLM_INSTALLED": "installiert",
		"S_LLM_SUM_MODEL": "Modell", "S_LLM_SUM_SIZE": "Größe", "S_LLM_SUM_COUNT": "installiert", "S_LLM_SUM_RAM": "Speicher",
		"S_LLM_NOPICK": "nicht gewählt", "S_NO_PROMPTS": "Noch keine Prompts", "S_PROF_DRAG": "ziehen, um die Reihenfolge zu ändern",
		"S_PROF_NAME_PH": "wie der Prompt heißen soll", "S_PROF_TEST_PH": "Satz zum Ausprobieren eingeben",
		"S_PF_NEW": "Neuer Prompt", "S_PF_EDIT": "Prompt bearbeiten",
		"S_POST_NO_MODEL": "an, aber kein Modell gewählt", "S_POST_NO_API": "an, aber kein Server eingerichtet", "S_POST_BAD": "Server antwortete nicht: %s", "S_POST_NO_PROMPT": "an, aber kein Prompt ausgewählt", "S_API_TEST": "Verbindung testen", "S_API_TEST_RUN": "Prüfe…", "S_API_TEST_OK": "Der Server hat geantwortet", "S_API_CLEAR": "Löschen", "S_API_CLEAR_ASK": "Adresse, Modell und Schlüssel des externen Servers löschen? Die Nachbearbeitung kehrt zum lokalen Modell zurück.", "S_RAM_AVAIL": "Verfügbarer Speicher: %s GB von %s GB", "S_RAM_OF": "%s GB von %s GB",
		"S_REPL_ADD": "Ersetzung hinzufügen", "S_REPL_FROM_PH": "git hub", "S_REPL_TO_PH": "GitHub",
		"S_REPL_WHOLE": "ganze Wörter", "S_REPL_CASE": "Groß-/Kleinschreibung", "S_REPL_EMPTY": "Noch keine Ersetzungen",
		"S_PASTE_DELAY": "Verzögerung vor dem Einfügen", "S_PASTE_DELAY_SUB": "wenn das Programm den Text noch nicht annimmt",
		"S_OVPOS": "Wo die Leiste erscheint", "S_OVPOS_SUB": "am Cursor — neben der Eingabestelle; zeigt die App sie nicht, dann neben dem Mauszeiger",
		"S_OVPOS_CARET": "Am Cursor",
		"S_OVTEXT": "Erkannten Text anzeigen", "S_OVTEXT_SUB": "auf der Leiste nach dem Einfügen, statt der Zeichenzahl",
		"S_OVERLAY": "Leiste anzeigen", "S_OVERLAY_SUB": "während des Diktats zeigt der Bildschirm, dass aufgenommen wird", "S_TYPEMODE": "Zeichenweise Eingabe (für Felder ohne Einfügen)",
		"S_RECLANG": "Sprache der Rede", "S_RECAUTO": "Automatisch",
		"S_LANG_KEY": "Eigenes Kürzel", "S_LANG_KEY_SET": "Zuweisen…", "S_LANG_KEY_CLEAR": "Kürzel entfernen", "S_LANG_KEY_HINT": "Halten Sie es gedrückt, um in dieser Sprache mit ihrem Modell zu diktieren. Das Hauptkürzel verwendet weiterhin die oben gewählte Sprache der Rede.",
		"S_DL": "Laden", "S_DEL": "Löschen",
		"S_M_BASE": "schnell, für schwache PCs", "S_M_SMALL": "ausgewogen", "S_M_MED": "Whisper für jede Sprache; das Modell, das übersetzt", "S_M_TURBO": "beste Genauigkeit auf CPU", "S_M_GIGAAM": "genauer auf Russisch, setzt Satzzeichen selbst", "S_M_PARAKEET": "25 europäische Sprachen, setzt Satzzeichen selbst",
		"S_THREADS":  "CPU-Threads", "S_MINMS": "Min. Aufnahme, ms", "S_MAXSEC": "Max. Aufnahme, s",
		"S_AUTOSTART": "whisper-server automatisch starten", "S_PORT": "Port", "S_SERVEREXE": "Pfad zu whisper-server", "S_SERVEREXE_SUB": "wird automatisch ausgefüllt; nur ändern, wenn der Server woanders liegt", "S_EXE_RESET": "Zurücksetzen", "S_EXE_WARN": "Die App findet whisper-server neben sich. Mit einem handgeschriebenen Pfad startet die Erkennung nach dem Verschieben des Ordners nicht mehr. Ändern?", "S_RESET_ALL": "Einstellungen zurücksetzen", "S_RESET_ALL_SUB": "alles außer Modellen und Verlauf auf Werkszustand", "S_RESET_ALL_BTN": "Zurücksetzen", "S_RESET_ALL_ASK": "Alle Einstellungen auf Werkszustand? Modelle, Verlauf und Prompts bleiben erhalten.", "S_RELOAD_CFG": "config.json neu einlesen", "S_RELOAD_CFG_SUB": "falls Sie die Datei von Hand bearbeitet haben", "S_RELOAD_CFG_BTN": "Neu einlesen", "S_UPD_FOUND": "Version %s ist da", "S_THEME": "Farbe", "S_THEME_SUB": "Farbe von Fenster, Leiste und Symbol im Infobereich", "S_THEME_GREEN": "Grün", "S_THEME_AMBER": "Bernstein", "S_THEME_BLUE": "Blau", "S_THEME_PINK": "Rosa", "S_THEME_EDITOR": "Editor", "S_THEME_NEON": "Neon", "S_WND_MAX": "Bildschirm füllen", "S_WND_RESTORE": "Vorherige Größe", "S_WND_MIN": "In den Infobereich", "S_WND_CLOSE": "Fenster schließen", "S_SKIN": "Design", "S_SKIN_SUB": "Schrift, Form, Effekte und Bewegung", "S_SKIN_TERMINAL": "Terminal", "S_SKIN_SOFT": "Sanft", "S_SKIN_PAPER": "Dokument", "S_SKIN_FLUENT": "Fluent", "S_SKIN_STUDIO": "Studio",
		"S_SERVERURL": "Externer Server (URL)", "S_URLHINT": "Falls gesetzt, wird kein lokaler Server gestartet",
		"S_STT_SRV": "Erkennungsserver",
		"S_STT_SRV_HINT": "Whisper-Modelle laufen in einem eigenen Programm. Es kann auf diesem oder auf einem anderen Rechner laufen — wählen Sie, welches genutzt wird.",
		"S_SRV_LOCAL": "Auf diesem Rechner",
		"S_SRV_REMOTE": "Auf einem anderen Rechner",
		"S_SRV_REMOTE_HINT": "Derselbe whisper-server, nur woanders gestartet: Heimserver, Rechner mit Grafikkarte, der Rechner nebenan.",
		"S_SRV_K_AUTO": "Autostart",
		"S_SRV_K_FILE": "Datei",
		"S_SRV_K_ADDR": "Adresse",
		"S_SRV_K_CHECK": "letzte Prüfung",
		"S_SRV_NEAR": "whisper-server.exe neben der App",
		"S_SRV_NOADDR": "nicht gesetzt",
		"S_SRV_NOCHECK": "nie geprüft",
		"S_SRV_LOCAL_DLG": "Lokaler Erkennungsserver",
		"S_SRV_ADDR": "Serveradresse",
		"S_SRV_ADDR_SUB": "Adresse des whisper-server auf dem anderen Rechner, mit Port",
		"S_SRV_ON": "ein",
		"S_SRV_OFF": "aus",
		"S_SRV_K_THREADS": "CPU-Threads",
		"S_SRV_K_PORT": "Port",
		"S_SRV_DOWN": "Erkennung nicht verfügbar",
		"S_SRV_DOWN_WHY": "der externe Erkennungsserver ist nicht eingerichtet — Adresse in den Einstellungen setzen",
		"S_SRV_DOWN_GO": "Servereinstellungen öffnen",
		"S_SRV_WARN_NOW": "Das Diktat funktioniert gerade nicht: Der externe Server ist gewählt, seine Adresse fehlt.",
		"S_SRV_WARN_LATER": "Sobald ein Whisper-Modell gewählt wird, funktioniert die Erkennung nicht: Die Adresse des externen Servers fehlt.",
		"S_SAVED":      "Gespeichert",
		"S_ABOUT_HTML": "<p><b>Stimme → Text an der Cursorposition.</b></p><p>Cursor in ein Eingabefeld setzen, Shortcut halten, sprechen, loslassen — der Text wird eingefügt.</p><p>Vollständig lokal und offline. Technik: <b>Go + WinAPI</b>, <b>WebView2</b>, <b>whisper.cpp</b>, <b>llama.cpp</b>, <b>miniaudio</b>; Modelle von Hugging Face.</p><p>Logs überschreiten nie ~2 MB.</p>",
		  "S_SEARCH": "Einstellung finden…",
		"S_GRP_GENERAL": "Allgemein", "S_GRP_SPEECH": "Sprachverarbeitung", "S_GRP_INFO": "Infos", "S_NAV_POST": "Nachbearbeitung", "S_NAV_HELP": "Hilfe", "S_NAV_CONTACTS": "Kontakte", "S_HIST_ADD": "Hinzufügen", "S_CONTACT_MAIL": "E-Mail", "S_DICT_MODEL": "Erkennungsmodell", "S_LIB_ACC": "Genauigkeit", "S_LIB_SPD": "Tempo",
		"S_HELP_TOC": "Auf dieser Seite",
		"S_HELP_TOC_SHOW": "Inhalt anzeigen — das Fenster wird breiter",
		"S_HELP_TOC_HIDE": "Inhalt ausblenden und Fensterbreite zurücksetzen",
		"S_CONTACT_TITLE": "Kontakt aufnehmen",
		"S_ABOUT_DEPS": "Externe Module",
		"S_ABOUT_DEPS_HINT": "Fremder Code im Programm und seine Lizenzen. Ein Klick auf den Namen öffnet die Projektseite.",
		"S_DEP_WHISPER": "führt Whisper-Modelle aus",
		"S_DEP_LLAMA": "Nachbearbeitung, GGUF-Modelle, Übersetzung der Untertitel auf der Grafikkarte (llama-server-gpu.exe)",
		"S_DEP_VULKAN": "Header und Importbibliothek der Engine für die Grafikkarte; die Vulkan-Laufzeit selbst kommt mit dem Grafiktreiber",
		"S_DEP_BERGAMOT": "die leichte Übersetzungs-Engine auf dem Prozessor (fast-translator.exe) und ihre Sprachpakete",
		"S_DEP_SHERPA": "Engine für GigaAM, Parakeet, Canary, Qwen, Moonshine",
		"S_DEP_GGML": "Tensor-Bibliothek in whisper.cpp und llama.cpp",
		"S_DEP_ONNX": "führt die Modelle in sherpa-onnx aus und als onnxruntime.dll neben dem Programm das Satzende-Modell in punct-engine.exe",
		"S_DEP_WEBVIEW": "Einstellungsfenster auf WebView2",
		"S_DEP_WV2RT": "Windows-Komponente, die dieses Fenster zeichnet",
		"S_DEP_MALGO": "Mikrofonaufnahme",
		"S_DEP_MINIAUDIO": "Audioschicht in malgo",
		"S_DEP_WS": "Verbindung zum sherpa-server",
		"S_DEP_XSYS": "WinAPI-Aufrufe aus Go",
		"S_DEP_WINLOADER": "DLL-Laden in go-webview2",
		"S_DEP_PLEX": "Schrift der Oberfläche",
		"S_DEP_HF": "Katalog, aus dem Modelle geladen werden",
		"S_CONTACT_HINT": "Eine persönliche Frage per E-Mail. Einen Fehler oder eine Idee schreiben Sie besser im Repository auf: Dort sehen alle sie und auch, was daraus geworden ist.",
		"S_CONTACT_REPO": "Repository",
		"S_CONTACT_ISSUES": "Fehler und Ideen",
		"S_CONTACT_WRITE": "Schreiben",
		"S_CONTACT_OPEN": "Öffnen",
		"S_CONTACT_REPORT": "Melden",
		"S_CONTACT_COPY": "Kopieren",
		"S_CONTACT_MAIL_WHY": "Eine Frage, die nicht alle angeht: eine Einstellung, die Arbeit, etwas Persönliches.",
		"S_CONTACT_REPO_WHY": "Der Code des Programms, alle Versionen und wie man es selbst baut.",
		"S_CONTACT_ISSUES_WHY": "Ein Fehler oder eine Idee, für alle sichtbar, mit Antwort und dem, was getan wurde.",
		"S_STATE_ACTIVE": "Erkennt",
		"S_STATE_USED": "Eingesetzte Modelle",
		"S_STATE_INST": "Lokal installiert",
		"S_STATE_INST_SUB": "Modelle auf der Festplatte, bereit zur Zuweisung",
		"S_PRESETS": "Welches Modell für welche Sprache",
		"S_PRESETS_HINT": "Das Modell der Zeile «Automatisch» bedient alle Sprachen ohne eigenes Modell — sie stehen grau in der Liste. Klicken Sie eine Sprache an, um ihr ein eigenes zu geben. Dasselbe Modell erkennt auch, welche Sprache gesprochen wird, wenn keine Ausgangssprache gesetzt ist.",
		"S_MFOLDER": "Eigenes Modell",
		"S_DICT_SAVE": "Speichern",
		"S_OWNM_SUB": "Fügen Sie ein lokales Spracherkennungsmodell hinzu",
		"S_OWNM_ONEFILE": "Eine Datei",
		"S_OWNM_FOLDERF": "Ordner mit den Modelldateien",
		"S_OWNM_S1": "Öffnen Sie den Modellordner",
		"S_OWNM_S1S": "Zielordner:",
		"S_OWNM_S2": "Kopieren Sie das Modell",
		"S_OWNM_S2S": "Wählen Sie eine der unterstützten Strukturen",
		"S_OWNM_S3": "Starten Sie die Anwendung neu",
		"S_OWNM_S3S": "Das Modell erscheint für die Sprachen, die es unterstützt",
		"S_AS_AUTO": "wie automatische Erkennung",
		"S_REC_CHIP": "empfohlen",
		"S_BACK_AUTO": "Zurück zur automatischen Erkennung",
		"S_LANGS_COUNT": "Sprachen: %d",
		"S_LANGS_UNKNOWN": "Sprachen: unbekannt",
		"S_TR_EN": "übersetzt in %d Sprachen",
		"S_TR_LIST": "übersetzt: %s",
		"S_DL_GOING": "wird geladen:",
		"S_OPEN_FOLDER": "Ordner öffnen",
		"S_UNLOAD_GO": "Entladen",
		"S_UNLOADED": "Entladen",
		"S_NOT_FOR_LANG": "%s erkennt diese Sprache nicht",
		"S_MANUAL_NOTE": "Kann nicht aus der App geladen werden — die Lizenz verbietet die Weitergabe. Laden Sie das Archiv selbst und entpacken Sie es nach models/moonshine-uk.",
		"S_MANUAL_LINK": "Selbst laden",
		"S_HF_FIT": "nur was auf diesen Rechner passt",
		"S_HF_HIDDEN": "ausgeblendet: %s",
		"S_WIZ_SKIP_DL": "Später laden",
		"S_WIZ_SKIP_NOTE": "Ohne Modell funktioniert das Diktieren nicht. Laden können Sie es auf der Registerkarte „Modelle“.",
		"S_M_GIGAAM2": "die Vorgängergeneration des russischen Modells: gleiches Tempo, aber ohne Satzzeichen",
		"S_M_MOONUK": "ukrainisches Moonshine-Modell: schnell und leicht, ohne Satzzeichen",
		"S_M_LOCAL": "im Ordner models gefunden; Eigenschaften unbekannt, darum keine Balken",
		"S_ALL_LANGS": "alle Sprachen",
		"S_NAV_LIBRARY": "Modelle",
		"S_LIB_COUNT": "one:%d Modell|other:%d Modelle",
		"S_LIB_NONE": "Noch ist nichts installiert.",
		"S_LIB_GET": "Modelle zum Herunterladen",
		"S_LIB_GET_ASR": "Für Diktat und Untertitel — Modelle, die Sprache in Text verwandeln.",
		"S_LIB_GET_TRM": "Zum Übersetzen der Untertitel – Übersetzungsmodelle, wir empfehlen %s.",
		"S_LIB_GET_MOVE": "Ein heruntergeladenes Modell wandert nach „Installierte Modelle“.",
		"S_LIB_GET_ALL": "Alles aus der Liste des Programms ist bereits installiert.",
		"S_LIB_HF": "Suche auf Hugging Face",
		"S_LIB_HF_HINT": "Für die Nachbearbeitung — Modelle, die Text bearbeiten. Suchen Sie ein Modell und laden Sie es herunter: Es erscheint unter „Installierte Modelle“, eingeschaltet wird es auf der Registerkarte „Nachbearbeitung“.",
		"S_LIB_USE_DICT": "wird zum Diktieren genutzt: %s",
		"S_LIB_USE_DICT_SUBS": "wird zum Diktieren genutzt: %s, und für Untertitel",
		"S_LIB_USE_SUBS": "wird für Untertitel genutzt",
		"S_LIB_USE_POST": "wird für die Nachbearbeitung genutzt",
		"S_LIB_USE_TR": "wird für die Übersetzung der Untertitel genutzt",
		"S_LIB_UNUSED": "nicht in Gebrauch",
		"S_LIB_TURN_ON": "einschalten:",
		"S_LIB_DEL_USED": "Das Modell „%s“ %s. Löschen? Dort muss dann ein anderes Modell gewählt werden.",
		"S_LIB_DEL_LANGS": "Das Modell „%s“ %s. Löschen? An seiner Stelle arbeitet das Modell von „Automatisch“.",
		"S_LIB_DEL_NOAUTO": "Das Modell „%s“ %s. Löschen? Das Modell von „Automatisch“ ist nicht installiert — das Diktat in diesen Sprachen funktioniert erst, wenn Sie es herunterladen.",
		"S_LIB_DEL_AUTO": "Das Modell „%s“ %s. Löschen? „Automatisch“ wechselt zu %s.",
		"S_LIB_DEL_LAST": "Das Modell „%s“ %s. Löschen? Ein anderes Erkennungsmodell gibt es auf diesem Computer nicht — das Diktieren funktioniert erst wieder, wenn Sie eines herunterladen.",
		"S_JUMP_BLOCK": "Registerkarte „%s“, Block „%s“",
		"S_JUMP_CARD": "Registerkarte „%s“, Karte „%s“",
		"S_TERMS_PLATE": "Nutzungsbedingungen ↗",
		"S_HF_CLEAR": "Leeren",
		"S_HF_HAVE": "installiert",
		"S_LANG_GET_OTHER": "Ein anderes Modell herunterladen:",
		"S_LANG_NONE": "Auf diesem Computer gibt es kein passendes Modell.",
		"S_NOT_INST_SIZE": "nicht installiert · %s",
		"S_POST_FIND": "Ein anderes Modell suchen und laden:",
		"S_POST_DROP": "Ein unnötiges löschen:",
		"S_POST_NONE": "Auf diesem Computer gibt es kein Bearbeitungsmodell.",
		"S_POST_FIND_ONE": "Ein Modell suchen und laden:",
		"S_RAM_ABOUT": "≈%s RAM",
		"S_OVPOS_SCHEME_SUB": "klicken Sie auf den Bildschirm — die Leiste landet dort",
		"S_OVDRAG": "Ziehen Sie sie, wohin Sie wollen",
		"S_OVMON": "Bildschirm",
		"S_OVMON_SUB": "auf welchem Monitor die Leiste erscheint",
		"S_OVMON_CURSOR": "Der Bildschirm mit dem Cursor",
		"S_M_NEMOTRON": "schreibt beim Sprechen: der Text erscheint auf der Leiste, während Sie reden; 40 Sprachen, setzt Satzzeichen selbst",
		"S_M_TINY": "das kleinste und schnellste, für sehr schwache Rechner; spürbar ungenauer",
		"S_STATE_LOADED": "Gerade im Speicher",
		"S_STATE_WEEK": "Diese Woche",
		"S_ST_SUMMARY": "Übersicht", "S_ST_OVERLAY": "Leiste auf dem Bildschirm", "S_ST_BEEP": "Tonsignal", "S_ST_AUTORUN": "Start mit Windows", "S_ST_POST": "Nachbearbeitung", "S_ST_LOCAL": "lokal", "S_ST_CHECKED": "geprüft %s", "S_ST_GB": "%s GB", "S_ST_MB": "%s MB", "S_ST_ON_M": "an", "S_ST_OFF_M": "aus", "S_ST_MIC_OK": "Signal ist in Ordnung", "S_ST_MIC_BAD": "das Mikrofon schweigt", "S_ST_CHECK": "Prüfen", "S_ST_RECOG": "erkannt von %s", "S_ST_VER": "Version %s", "S_ST_LATEST": "aktuell", "S_ST_OUTDATED": "veraltet", "S_ST_UPD_OK": "Sie haben die neueste Version", "S_ST_UPD_DL": "Update wird geladen…",
		"S_ST_QUICK": "Schnelleinstellungen",
		"S_ST_MODELS": "Modelle",
		"S_ST_READY": "Bereit zum Diktieren",
		"S_ST_OFF": "Im Infobereich ausgeschaltet",
		"S_ST_OFF_SUB": "das Kürzel tut nichts, bis Sie es wieder einschalten",
		"S_ST_ENABLE": "Einschalten",
		"S_ST_GOTO": "Diese Einstellung auf ihrem Tab öffnen",
		"S_NAV_STATS": "Statistik",
		"S_STATS_TODAY": "Heute",
		"S_STATS_CARD_EMPTY": "Noch kein Diktat. Hier sehen Sie, wie viel Sie diktiert und wie viel Zeit Sie gespart haben.",
		"S_STATS_AT_WPM": "one:bei %d Wort pro Minute|other:bei %d Wörtern pro Minute",
		"S_STATS_SUMMARY": "Bilanz",
		"S_STATS_PERIOD": "Zeitraum",
		"S_STATS_PALL": "Gesamte Zeit",
		"S_STATS_PW": "Woche",
		"S_STATS_PM": "Monat",
		"S_STATS_PQ": "Quartal",
		"S_STATS_PH": "Halbjahr",
		"S_STATS_PY": "Jahr",
		"S_STATS_PCUSTOM": "Eigener Zeitraum",
		"S_STATS_IN_W": "In der Woche",
		"S_STATS_IN_M": "Im Monat",
		"S_STATS_IN_Q": "Im Quartal",
		"S_STATS_IN_H": "Im Halbjahr",
		"S_STATS_IN_Y": "Im Jahr",
		"S_STATS_IN_ALL": "Insgesamt",
		"S_STATS_FROM": "von",
		"S_STATS_TO": "bis",
		"S_STATS_FROM_A": "Beginn des Zeitraums",
		"S_STATS_TO_A": "Ende des Zeitraums",
		"S_STATS_BYWEEK": "Nach Wochen",
		"S_STATS_BYMONTH": "Nach Monaten",
		"S_STATS_BYWEEK_HINT": "Wörter pro Woche; die laufende Woche ist hervorgehoben",
		"S_STATS_CAL": "Datum wählen",
		"S_STATS_CAL_PREV": "Vorheriger Monat",
		"S_STATS_CAL_NEXT": "Nächster Monat",
		"S_STATS_CAL_TODAY": "Heute",
		"S_STATS_WEEK_TIP": "Woche %s: %s",
		"S_STATS_F_COUNT": "Diktate",
		"S_STATS_F_WORDS": "Wörter",
		"S_STATS_F_SPEECH": "Minuten Sprache",
		"S_STATS_F_SAVED": "Gespart",
		"S_STATS_PER": "one:≈ %d Wort pro Diktat|other:≈ %d Wörter pro Diktat",
		"S_STATS_TODAY_N": "heute %s",
		"S_STATS_WPM": "one:%d Wort pro Minute|other:%d Wörter pro Minute",
		"S_STATS_WPM_LBL": "Wenn Sie tippen",
		"S_STATS_WPM_SUB": "Tippzeit minus Sprechzeit",
		"S_STATS_WHY": "Tippen %s − Sprechen %s",
		"S_STATS_WHY_NONE": "Tippen %s dauert nicht länger als Sprechen %s",
		"S_STATS_BYDAY": "Nach Tagen",
		"S_STATS_BYDAY_HINT": "Wörter pro Tag; heute ist hervorgehoben",
		"S_STATS_BYMONTH_HINT": "Wörter pro Monat; der laufende Monat ist hervorgehoben",
		"S_STATS_LANGS": "Sprachen",
		"S_STATS_LANGS_HINT": "Anteil der Wörter je Sprache",
		"S_STATS_APPS": "Programme",
		"S_STATS_APPS_HINT": "Wohin diktiert wurde: Anteil der Wörter",
		"S_STATS_OTHER": "Andere",
		"S_STATS_SPEED": "Tempo",
		"S_STATS_SPEED_HINT": "Wie lange der Text im Schnitt auf sich warten lässt, nachdem Sie die Tasten losgelassen haben",
		"S_STATS_SUBS": "Untertitel",
		"S_STATS_LISTENED": "Zugehört",
		"S_STATS_TRANSLATED": "Übersetzt",
		"S_STATS_TR_SHARE": "%s der Zeit",
		"S_STATS_PAIRS_HINT": "Übersetzung nach Sprachpaaren",
		"S_STATS_PRIVACY": "Die Statistik bleibt nur auf diesem Rechner: Zahlen pro Tag, ohne den Text der Diktate.",
		"S_STATS_RESET": "Statistik zurücksetzen",
		"S_STATS_RESET_ASK": "Die gesamte Statistik zurücksetzen? Die Zahlen aller Tage werden gelöscht und lassen sich nicht wiederherstellen.",
		"S_MT_STATS": "Statistik zurücksetzen",
		"S_STATS_EMPTY_TITLE": "Noch kein Diktat",
		"S_STATS_EMPTY_SUB": "Halten Sie das Tastenkürzel gedrückt und sprechen Sie. Nach dem ersten Diktat erscheinen hier Wörter pro Tag, Sprachen, Programme und das Erkennungstempo.",
		"S_STATS_WORDS": "one:%d Wort|other:%d Wörter",
		"S_STATS_DICTS": "one:%d Diktat|other:%d Diktate",
		"S_STATS_SEC": "%s s",
		"S_STATS_H": "%s h",
		"S_STATS_M": "%s min",
		"S_STATS_HM": "%s h %s min",
		"S_ST_HOTKEY_GO": "Kürzel ändern",
		"S_ST_UPD_LAST": "Version %s — die neueste",
		"S_ST_UPD_HAVE": "Version %s ist verfügbar",
		"S_ST_MEM": "%s GB frei von %s",
		"S_ST_MEM_SUB": "im Speicher: %s · auf der Platte: %s, %s GB",
		"S_ST_MEM_NONE": "nichts",
		"S_ST_LANG": "Sprache",
		"S_ST_ASR": "Erkennung",
		"S_ST_ON": "an",
		"S_ST_OFF_W": "aus",
		"S_ST_ON_F": "an",
		"S_ST_OFF_F": "aus",
		"S_ST_ACTIVE": "aktiv",
		"S_ST_IDLE": "nicht gestartet",
		"S_ST_DISK": "auf der Platte, %s",
		"S_ST_AUTORUN_SUB": "die App startet nicht von selbst",
		"S_ST_OVERLAY_SUB": "beim Aufnehmen sichtbar",
		"S_REPL_LANG": "Sprache der Regel",
		"S_REPL_LANG_ALL": "alle Sprachen",
		"S_M_CANARY": "Englisch, Deutsch, Spanisch, Französisch — und übersetzt selbst zwischen ihnen",
		"S_M_QWEN3": "rund 30 Sprachen, setzt Satzzeichen selbst; das schwerste und genaueste im Katalog",
		"S_POSTAPI": "Externer Server",
		"S_POST_HINT": "Bearbeitet den erkannten Text nach Ihren Prompts: entfernt Füllwörter, richtet die Zeichensetzung, ändert den Stil. Aus — der Text wird so eingefügt, wie er erkannt wurde.",
		"S_POST_MODEL": "Modell",
		"S_SRC_LOCAL": "Lokal",
		"S_SRC_USED": "in Gebrauch",
		"S_HF_GO": "Suchen",
		"S_POSTAPI_HINT": "Standardmäßig leer — die Nachbearbeitung läuft lokal. Tragen Sie eine Adresse ein, und die Prompts laufen auf einem externen Server: OpenAI, Groq, eigenes vLLM — alles mit kompatibler API.",
		"S_POSTAPI_URL": "Adresse",
		"S_POSTAPI_URL_SUB": "leer = das lokale Modell; Beispiel: https://api.openai.com/v1",
		"S_POSTAPI_MODEL": "Modell",
		"S_POSTAPI_KEY": "API-Schlüssel",
		"S_POSTAPI_KEY_SET": "Schlüssel gespeichert (mit Windows DPAPI verschlüsselt)",
		"S_POSTAPI_KEY_NONE": "kein Schlüssel",
		"S_POSTAPI_SAVE": "Schlüssel speichern",
		"S_POSTAPI_TIMEOUT": "Antwortzeit", "S_SEC_SHORT": "s",
		"S_POSTAPI_WARN": "⚠ Der erkannte Text Ihrer Diktate geht an diese Adresse. Ton verlässt den Rechner nie. Der Schlüssel liegt verschlüsselt.",
		"S_POSTAPI_ASK": "Erkannten Text an %s senden? Der Ton bleibt auf diesem Rechner, der Text verlässt ihn aber.",
		"S_POSTAPI_BADGE": "externer Server",
		"S_NOT_INSTALLED": "nicht installiert",
		"S_NAV_STATE": "Status", "S_NAV_DICT": "Steuerung & Verhalten", "S_NAV_MIC": "Mikrofon", "S_NAV_MODELS": "Sprachen",
		"S_NAV_TEXT": "Regeln", "S_NAV_TR": "Übersetzung", "S_NAV_SYSTEM": "System", "S_NAV_ABOUT": "Über",
		"S_STATE_HINT": "halten und sprechen — der Text landet dort, wo der Cursor steht",
		"S_STATE_PROC": "Nachbearbeitung",
		"S_CHANGE_MODEL": "Wechseln", "S_PICK_MODEL": "Auswählen", "S_STATE_GET": "Laden",
		"S_RETRY": "Erneut versuchen", "S_BERR_OPEN": "Servereinstellungen öffnen",
		"S_STATE_LAST": "Letztes Diktat", "S_STATE_COPY": "Kopieren", "S_STATE_MEM": "Speicher",
		"S_STATE_MEM_SUB": "Modelle bleiben geladen, der erste Satz kommt ohne Verzögerung",
		"S_HOTMODE":       "Modus", "S_HOTMODE_HOLD": "halten", "S_HOTMODE_TOGGLE": "umschalten",
		"S_SUB_HOTMODE": "Tasten halten oder einmal drücken zum Starten und noch einmal zum Beenden",
		"S_SILENCE":     "Bei Stille beenden", "S_SILENCE_MS": "Pause vor dem Beenden, ms",
		"S_SUB_SILENCE": "Modus „umschalten“: sobald Sie etwas gesagt haben, beendet eine Pause die Aufnahme, als hätten Sie die Tasten erneut gedrückt",
		"S_SUB_SILENCE_MS": "wie lange Sie schweigen dürfen; vor Ihren ersten Worten endet die Aufnahme nie",
		"S_SUB_MINMS":   "ignoriert versehentliche Tastendrücke",
		"S_SUB_ENTER":   "schickt die Nachricht sofort ab",
		"S_SUB_CLIP":    "Bilder und Dateien kommen unverändert zurück",
		"S_SUB_TYPE":    "hilft dort, wo ein Feld das Einfügen verweigert",
		"S_SEC_OVERLAY": "Bildschirmanzeige",
		"S_MIC_CHECK":   "Mikrofon prüfen", "S_MIC_CHECK_SUB": "drei Sekunden Aufnahme und ein Urteil: Pegel, Übersteuerung, ob Sprache da ist", "S_MIC_CHECKING": "Prüfe…",
		"S_MCHECK": "Installierte Modelle prüfen", "S_MCHECK_SUB": "vergleicht die Dateien mit den Referenz-Prüfsummen; ein beschädigtes Modell muss gelöscht und neu geladen werden", "S_MCHECK_GO": "Prüfen", "S_MCHECK_RUN": "Prüfe…",
		"S_IDLE_UNLOAD": "Modelle bei Leerlauf entladen",
		"S_IDLE_UNLOAD_SUB": "gab es die gewählte Zeit lang weder Diktat noch Untertitel, geben die Modelle den Speicher frei; das nächste Diktat lädt das Modell neu, und der Text erscheint ein paar Sekunden später",
		"S_IDLE_NEVER": "nicht entladen",
		"S_IDLE_5": "nach 5 Minuten",
		"S_IDLE_10": "nach 10 Minuten",
		"S_IDLE_30": "nach 30 Minuten",
		"S_IDLE_60": "nach einer Stunde",
		"S_HIST_INSERT": "Einfügen",
		"S_MIC": "Mikrofon", "S_MIC_DEFAULT": "Systemstandard", "S_MIC_REFRESH": "Liste aktualisieren",
		"S_MIC_LEVEL": "Eingangspegel", "S_MIC_QUIET": "still",
		"S_SUB_THREADS": "mehr Threads sind nicht immer schneller — messen Sie es auf Ihrem Rechner",
		"S_SEC_LLM":     "Bearbeitungsmodell",
		"S_PUNCT":       "Satzzeichen und Großschreibung", "S_SUB_PUNCT": "woher Satzzeichen und Großschreibung kommen",
		"S_PUNCT_MODEL": "vom Modell", "S_PUNCT_LLM": "vom Bearbeitungsmodell", "S_PUNCT_OFF": "entfernen",
		"S_SUB_DICT": "Wörterbuch", "S_SUB_PROMPTS": "Prompts",
		"S_SUB_TRTARGET": "in sie wird der Text übersetzt; der Dialog auf der Leiste bietet sie zuerst an",
		"S_REMOTE_ABOUT": "Ein entfernter Server ist eingestellt: Audio wird dorthin gesendet, und das Versprechen oben gilt so lange nicht.",
		"S_UPD":          "Aktualisierungen", "S_UPD_CHECK": "Nach Updates suchen", "S_UPD_AUTO": "Beim Start prüfen",
		"S_SUB_UPD":  "die einzige Netzwerkanfrage außer Modell-Downloads",
		"S_UPD_NONE": "Sie haben die neueste Version", "S_BADGE_MODELS": "Installierte Modelle", "S_BADGE_MISS": "Ein Modell ist nicht geladen", "S_BADGE_SYSTEM": "Warnungen brauchen Aufmerksamkeit", "S_BADGE_HIST": "Einträge im Verlauf", "S_LOG_OPEN": "Protokoll öffnen", "S_LOG": "Protokoll", "S_LOG_SUB": "alles, was die App über sich schreibt", "S_UPD_AVAIL": "Version %s ist verfügbar.",
		"S_UPD_GO": "Aktualisieren", "S_UPD_ERR": "Update-Prüfung fehlgeschlagen", "S_UPD_DL": "Update wird geladen…",
		"S_SEC_SERVICE": "Dienst", "S_SUB_AUTOSTART": "ausschalten, wenn Sie den Server selbst starten",
		"S_SUB_PORT":    "die Erkennung startet sich selbst neu",
		"S_MODEL_READY": "Modell geladen — wählen Sie es aus, um zu wechseln",
		"S_FIT_OK":      "passt", "S_FIT_WARN": "knapp", "S_FIT_BAD": "zu wenig RAM", "S_RAM": "Arbeitsspeicher:",
		"S_HF_PH":       "Modellname — z. B. qwen2.5 instruct",
		"S_NO_LLM":      "Noch keine Modelle installiert — im Suchfeld unten eines finden und laden.",
		"S_NO_LLM_PROF": "Prompts stehen zur Verfügung, sobald ein Modell installiert ist — der Block „Modell“ oben auf dieser Registerkarte.",
		"S_UPDATED":     "Modell zuletzt aktualisiert", "S_PROF_EDIT": "Bearbeiten", "S_PROF_CLOSE": "Einklappen",
		"S_CONFIRM_DEL": "Modell „%s“ löschen? Es kann erneut geladen werden.", "S_FREE": "frei",
		"S_REMOTE_WARN":    "Audio wird an diesen Server gesendet. Der lokale Modus ist aus.",
		"S_REMOTE_ASK":     "Audio wird nicht mehr auf diesem Rechner verarbeitet, sondern an %s gesendet. Fernmodus einschalten?",
		"S_REMOTE_BADGE":   "EXTERN",
		"S_OK":             "Ja", "S_CANCEL": "Abbrechen", "S_DL_START": "Laden", "S_DL_CANCEL": "Download abbrechen",
		"S_DL_ASK":    "Das Modell „%s“ ist nicht geladen (%s). Jetzt laden?",
		"S_NOT_FOUND": "nichts",   "S_AUTHOR_HTML": "<p style=\"font-size:15px;letter-spacing:2px\"><b>Vitalii Yemets</b></p>" +
			"<p>Autor und Entwickler von {app} — einem lokalen Diktierwerkzeug für Windows: Stimme wird direkt am Cursor zu Text, ohne Cloud, ohne Abo.</p>" +
			"<p>Das Projekt ist offen: Quellcode, Build-Pipeline und aktuelle Releases liegen auf GitHub.</p>" +
			"<ul>" +
			"<li>Repository: <span class=\"lnk\" onclick=\"appRepoLink()\">github.com/Vitalii-Yemets/holdtotype</span></li>" +
			"<li>Autorenprofil: <span class=\"lnk\" onclick=\"appAuthorLink()\">github.com/Vitalii-Yemets</span></li>" +
			"</ul>" +
			"<p>Fehler gefunden oder eine Idee — eröffnen Sie ein Issue im Repository.</p>",
		"S_HELP_HTML": "<p class=\"wh\" id=\"s-what\">Was das ist</p>" +
			"<p>Sie sprechen, und die Wörter erscheinen dort, wo der Cursor blinkt. Als hätten Sie sie getippt, nur schneller.</p>" +
			"<p class=\"hdim\">So sieht das aus. Sie klicken in ein Feld, in das Sie sonst tippen: eine E-Mail, einen Chat, ein Suchfeld, ein Dokument. Sie halten zwei Tasten gedrückt und sagen einen Satz mit normaler Stimme. Sie lassen los. Eine Sekunde später steht der Satz im Feld. Nichts umschalten, nichts kopieren: Die App arbeitet über jedem Programm und wartet im Hintergrund auf ihre Tasten.</p>" +
			"<p class=\"hdim\">Die ganze Arbeit erledigt Ihr Rechner. Ihre Stimme wird nicht gespeichert: Sie lebt ein paar Sekunden im Speicher, wird zu Text und ist weg. Ins Internet geht die App nur, wenn Sie ein Modell, das Übersetzungsmodell oder ein Sprachpaket herunterladen, auf Hugging Face nach einem Modell suchen und wenn sie nachsieht, ob eine neue Version erschienen ist; diese Prüfung lässt sich abschalten. Alles andere geht nur ins Netz, wenn Sie selbst einen externen Server für Erkennung, Nachbearbeitung oder Untertitelübersetzung gewählt haben.</p>" +
			"<p class=\"hdim\">Das Wort „Modell“ kommt unten oft vor. Es ist einfach eine Datei, die gesprochene Sprache entschlüsseln kann. Sie wird einmal heruntergeladen und liegt in einem Ordner neben der App; je größer sie ist, desto genauer hört sie und desto langsamer arbeitet sie. Modelle werden auf der Registerkarte „Modelle“ heruntergeladen, aus dem Speicher entladen und gelöscht; auf den Registerkarten „Sprachen“, „Nachbearbeitung“ und „Untertitel & Übersetzung“ werden sie nur aus den installierten gewählt.</p>" +
			"<p class=\"wh\" id=\"s-flow\">Was passiert, wenn Sie die Tasten loslassen</p>" +
			"<div class=\"hflow\">" +
			"<span>Aufnahme</span><em>→</em><span>Erkennung</span><em>→</em><span>Ersetzungen</span><em>→</em><span>Befehle</span><em>→</em><span>Übersetzung</span><em>→</em><span>Bearbeitung</span><em>→</em><span>Einfügen</span>" +
			"</div>" +
			"<p>Meist dauert das ein bis zwei Sekunden, und die einzelnen Schritte muss man nicht kennen. Kommt der Text aber einmal anders heraus als erwartet, sieht man an dieser Kette leicht, welcher Schritt ihn verändert hat.</p>" +
			"<ul>" +
			"<li><b>Aufnahme.</b> Solange die Tasten gedrückt sind, hört die App auf das Mikrofon. Einen zu kurzen Druck überhört sie, damit eine versehentlich berührte Taste kein Diktat startet.</li>" +
			"<li><b>Erkennung.</b> Die Stimme wird zu Buchstaben. Das übernimmt ein Modell. Russisch erledigt meist GigaAM, Polnisch Parakeet, die meisten anderen Sprachen Nemotron, und Whisper übernimmt die übrigen Sprachen und die Übersetzung; das sind nur Namen, von Hand auswählen müssen Sie sie nicht.</li>" +
			"<li><b>Ersetzungen.</b> Ihre persönliche Liste „gehört → gemeint“. Schreibt das Modell hartnäckig „git hub“ statt „GitHub“, korrigieren Sie das einmal, und danach wird es von selbst berichtigt.</li>" +
			"<li><b>Befehle.</b> Ein paar Wendungen wirken wie Schaltflächen. Sagen Sie „neue Zeile“, springt der Text in eine neue Zeile, und die Worte selbst landen nicht im Feld.</li>" +
			"<li><b>Übersetzung.</b> Wenn Sie sie eingeschaltet haben, sprechen Sie in einer Sprache, und der Text erscheint in einer anderen.</li>" +
			"<li><b>Bearbeitung.</b> Ein optionaler Schritt. Ein zweites Modell bringt den Text in Form: Es entfernt „ähm“ und „also quasi“, setzt die Kommas und gibt der Formulierung einen geschäftlichen Ton.</li>" +
			"<li><b>Einfügen.</b> Der Text landet im Feld. Was vor dem Diktat in Ihrer Zwischenablage lag, kommt wieder an seinen Platz.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Während all das läuft, ist unten auf dem Bildschirm eine schmale Leiste mit dem Namen des aktuellen Schritts zu sehen. An ihr erkennen Sie sofort: Die App arbeitet, sie hängt nicht.</p>" +
			"<p class=\"hdim\">Sind die Modelle aus dem Speicher entladen, per Schaltfläche oder nach Leerlauf, beginnt die Aufnahme trotzdem sofort beim Drücken, und die Erkennung läuft, sobald das Modell geladen ist: Die Leiste zeigt währenddessen das Laden, und der Text kommt ein paar Sekunden später als sonst.</p>" +
			"<p class=\"wh\" id=\"s-first\">Der erste Start</p>" +
			"<p>Beim ersten Start führt die App Sie durch drei Schritte. Das dauert eine Minute, danach können Sie diktieren.</p>" +
			"<ul>" +
			"<li><b>In welcher Sprache Sie diktieren werden.</b> Die wichtigste Frage: Passend zur Antwort wählt die App selbst ein geeignetes Modell und lädt es im Hintergrund herunter, der Fortschritt ist zu sehen. Weicht diese Sprache von der Sprache des Fensters ab, erscheint gleich darunter eine Zeile, in der Sie auch die Sprache der Oberfläche wechseln können.</li>" +
			"<li><b>Ausprobieren.</b> Das Tastenkürzel (standardmäßig Strg und die Windows-Taste; zum Ändern drücken Sie, was sich bequem mit einer Hand halten lässt), das Mikrofon mit einem live mitlaufenden Pegelbalken und ein Feld, in das Sie einen Probesatz diktieren. Bewegt sich der Balken beim Sprechen nicht, ist das falsche Mikrofon gewählt. Das Feld wird lebendig, sobald das Modell bereitsteht.</li>" +
			"<li><b>Fertig.</b> Der Schalter „Mit Windows starten“, und der Assistent ist abgeschlossen.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Jeden Schritt können Sie überspringen und später nachholen: All das steht auch in den Einstellungen. Das Modell lädt im Hintergrund weiter, auch wenn Sie schon weitergehen oder den Assistenten beenden, bevor es fertig ist. Wollen Sie den Assistenten noch einmal durchlaufen, starten Sie die App mit dem Zusatz <code>-wizard</code>. Nach einem Update erscheint er nicht mehr.</p>" +
			"<p class=\"wh\" id=\"s-overlay\">Die Leiste unten am Bildschirm</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hpill\"><span class=\"hdot\"></span><span>Sprechen…</span><span class=\"hbars\"><i style=\"height:6px\"></i><i style=\"height:13px\"></i><i style=\"height:9px\"></i><i style=\"height:16px\"></i><i style=\"height:7px\"></i><i style=\"height:12px\"></i></span><span>✕</span></div>" +
			"<div class=\"hcap\">so zeigt die App, dass sie Sie hört</div>" +
			"</div>" +
			"<p>Während des Diktats ist sie das Einzige, was auf dem Bildschirm zu sehen ist. Die Leiste ist klein, fängt die Maus nicht ab und stört nicht bei der Arbeit: Sie zeigt einfach, was gerade mit Ihrem Satz passiert.</p>" +
			"<ul>" +
			"<li><b>„Sprechen…“</b> Die Aufnahme läuft. Die Balken daneben zucken im Takt Ihrer Stimme. Liegen sie still, sind Sie nicht zu hören, und weiterzusprechen hat keinen Sinn.</li>" +
			"<li><b>„Erkenne…“</b> Sie haben die Tasten losgelassen, das Modell arbeitet. Meist ein bis zwei Sekunden. Das allererste Diktat nach dem Start dauert länger: In diesem Moment wird das Modell in den Speicher geladen.</li>" +
			"<li><b>„Übersetze…“</b> Die Übersetzung läuft.</li>" +
			"<li><b>„Bearbeite: Cleanup (1/2)“</b> Das zweite Modell bearbeitet den Text. Sie sehen, welche Anweisung gerade ausgeführt wird und wie viele es insgesamt sind.</li>" +
			"<li><b>„Eingefügt: 128 Zeichen“</b> Fertig, der Text steht schon im Feld. Die Leiste verschwindet nach ein paar Sekunden von selbst.</li>" +
			"<li><b>Das Kreuz.</b> Anders überlegt? Klicken Sie es in jedem Schritt an. Die Aufnahme wird verworfen, ins Feld gelangt nichts.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Die Leiste lässt sich ausschalten, in jede Ecke stellen, an den Cursor binden oder einfach mit der Maus dorthin ziehen, wo sie nicht stört. Das finden Sie auf der Registerkarte „Steuerung & Verhalten“.</p>" +
			"<p class=\"wh\" id=\"s-state\">Der Bildschirm „Status“</p>" +
			"<p>Dieser Bildschirm beantwortet eine Frage: Können Sie gerade diktieren? Wenn nicht, sagt er, warum, und bietet eine Schaltfläche, die dorthin führt, wo sich das beheben lässt. Der erste Block ist „Übersicht“: Diktierbereitschaft, Untertitel, Version, Speicher und Statistik. Jeder Sprung im Einstellungsfenster, ob Schaltfläche, Pfeil oder Plakette, öffnet die richtige Registerkarte und hebt die Stelle, zu der er führt, für ein paar Sekunden hervor, so wie die Suche in den Einstellungen das Gefundene hervorhebt.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hcard\"><span class=\"hled\"></span><div class=\"ht\"><b>Bereit zum Diktieren</b><span>halten und sprechen — der Text landet dort, wo der Cursor steht</span></div><span class=\"hkey\">ctrl</span><span style=\"color:var(--dim)\">+</span><span class=\"hkey\">win</span></div>" +
			"<div class=\"hcap\">das grüne Quadrat bedeutet, dass die App auf ihre Tasten hört</div>" +
			"</div>" +
			"<p>Die obere Karte gibt es in drei Varianten. <b>Grün</b>: Alles ist in Ordnung, daneben steht eine Erinnerung an die Tasten. <b>Gelb</b>: Sie haben die App über das Symbol im Infobereich neben der Uhr ausgeschaltet, und die Tasten tun nichts, bis Sie direkt auf der Karte „Einschalten“ drücken. <b>Rot</b>: Die Einstellungen widersprechen sich. Die Erkennung auf einem anderen Rechner ist gewählt, aber keine Adresse angegeben. Auf der roten Karte führt die Schaltfläche „Servereinstellungen öffnen“ zur Serverwahl auf der Registerkarte „System“.</p>" +
			"<p>Darunter steht, worauf man meist nur kurz schaut:</p>" +
			"<ul>" +
			"<li><b>Untertitel.</b> Die Karte direkt unter der obersten: ob die Untertitel aus sind, ihr Modell laden, laufen oder neu starten, mit dem Modell und wie der Text kommt, ihr Tastenkürzel, wenn eines gesetzt ist, eine Schaltfläche, die sie startet oder beendet, und ein Pfeil zur Registerkarte „Untertitel & Übersetzung“. Darunter stehen die Schalter „Übersetzung“ und „Mitschrift speichern“ und drei kleine Karten der Anordnung, dieselben wie auf der Registerkarte „Untertitel & Übersetzung“: in zwei Zeilen, in zwei Spalten oder nur Übersetzung. Solange der Schalter „Mitschrift speichern“ an ist, werden das Gehörte und die Übersetzung in Textdateien geschrieben. Er wirkt sofort, auch während die Untertitel laufen. Die Schaltfläche „Manuell starten“ startet die Untertitel direkt hier; haben sie kein eigenes Kürzel, steht an seiner Stelle die Schaltfläche „Zuweisen…“, die eines festlegt. Hören die Untertitel gewählte Programme oder zusätzlich das Mikrofon, nennt die Zeile unter dem Titel sie — „hören Zoom Meetings und das Mikrofon“ —, und spielt keines der gewählten Programme Ton ab, sagt sie, worauf die Untertitel warten.</li>" +
			"<li><b>Version.</b> Die Versionsnummer und die Schaltfläche „Prüfen“, die nachfragt, ob eine neuere Version erschienen ist. Wenn ja, sagt die App es gleich hier.</li>" +
			"<li><b>Speicher.</b> Wie viel davon frei ist, welches Modell gerade darin sitzt und wie viel alle Modelle auf der Festplatte belegen. Die Schaltfläche „Entladen“ gibt den Speicher sofort frei, etwa vor einem anspruchsvollen Spiel. Das nächste Diktat nach dem Entladen geht nicht verloren: die Aufnahme beginnt sofort, das Modell lädt währenddessen, und der Text erscheint ein paar Sekunden später.</li>" +
			"<li><b>Statistik.</b> Die Karte unter Version und Speicher: wie viele Wörter und Diktate heute und im gewählten Zeitraum, wie viel Zeit dieser Zeitraum bei Ihrem Tipptempo gespart hat und unter den Zahlen Balken mit den Wörtern des Zeitraums. Den Zeitraum wählen die Schaltflächen im Kopf der Karte: „Woche“, „Monat“, „Quartal“, „Halbjahr“, „Jahr“, „Gesamte Zeit“ und „Eigener Zeitraum“; es ist dieselbe Wahl wie auf der Registerkarte „Statistik“, und das Programm merkt sie sich. „Eigener Zeitraum“ öffnet die Registerkarte, auf der die Daten festgelegt werden. Vor dem ersten Diktat steht darin eine Zeile, was hier erscheinen wird. Der Pfeil öffnet die Registerkarte „Statistik“.</li>" +
			"<li><b>Schnelleinstellungen.</b> Fünf Karten mit dem Wichtigsten: Mikrofon, Sprache, Leiste, Ton, Start mit Windows. Sie zeigen, wie es gerade eingestellt ist, und der Pfeil führt zur Registerkarte, auf der man es ändert. Schalter gibt es hier mit Absicht nicht, damit nichts im Vorbeigehen verstellt wird.</li>" +
			"<li><b>Modelle.</b> Was installiert ist, was gerade arbeitet, für welche Sprachen es zuständig ist und was nur auf der Festplatte liegt.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-system\">Die Registerkarte „System“</p>" +
			"<p>Das Aussehen der App, ihr Zusammenspiel mit Windows und ein paar Schaltflächen für den Dienst. Im Alltag kommt man hierher etwa einmal im Jahr.</p>" +
			"<p class=\"hsub\">Wie die App aussieht</p>" +
			"<p>Drei Zeilen: Sprache der Oberfläche, Design und Farbe. Auf die Arbeit der App haben sie keinerlei Einfluss.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Sprache der Oberfläche</td><td>Die Sprache des Einstellungsfensters und der Beschriftungen auf der Leiste. Mit der Sprache des Diktats hat sie nichts zu tun: Das Fenster kann auf Deutsch sein, während Sie auf Englisch diktieren.</td></tr>" +
			"<tr><td>Design</td><td>Das Gesamtbild. Es gibt sieben: „Editor“ (Standard: Dunkelgrau mit Blau), „Fluent“ (wie die Einstellungen von Windows 11), „Studio“ (Graphit mit Orange, fast ohne Rundungen), „Sanft“ (helles Lila, abgerundet), „Dokument“ (Papier mit Blau), „Neon“ (Violett mit einem Verlauf von Rosa zu Türkis) und „Terminal“ (grüne Buchstaben auf Schwarz, Klammern um die Schaltflächen). Alle sieben sind in einer Schrift gesetzt, IBM Plex Mono. Gewählt wird es mit einer Karte: Jede zeigt ein kleines Fenster in diesem Design und seinen Namen, und das Einstellungsfenster ändert sich sofort.</td></tr>" +
			"<tr><td>Farbe</td><td>Ein Farbton nur für „Terminal“: Grün, Bernstein, Blau, Rosa. In derselben Farbe erscheinen auch die Leiste und das Symbol im Infobereich. Die anderen Designs haben ihre eigenen Farben, und die Zeile wird ausgeblendet.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Start und Updates</p>" +
			"<p>Hier legen Sie fest, ob die App mit dem System startet und ob sie nach neuen Versionen Ausschau hält.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Mit Windows starten</td><td>Die App startet bei der Anmeldung und wartet auf Ihre Tasten. Das ist ein gewöhnlicher Eintrag im Autostart, genau so einer, wie Sie ihn selbst dort anlegen könnten.</td></tr>" +
			"<tr><td>Beim Start prüfen</td><td>Einmal beim Start fragt die App nach, ob es eine neuere Version gibt. Sonst geht sie nicht ins Internet, abgesehen vom Herunterladen der Modelle. Schalten Sie das aus, dann müssen Sie sich selbst über neue Versionen informieren.</td></tr>" +
			"<tr><td>Aktualisierungen</td><td>Die Schaltfläche „Nach Updates suchen“ prüft sofort. Gibt es eine neuere Version, lädt die App sie herunter und installiert sie darüber: Einstellungen, Modelle und Verlauf bleiben erhalten.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Dienst</p>" +
			"<p>Drei Schaltflächen für den Fall, dass etwas schiefgegangen ist.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Protokoll</td><td>Die Schaltfläche „Protokoll öffnen“ öffnet die Datei, in der die App festhält, was sie getan hat: welches Modell gestartet ist, wie lange die Erkennung gedauert hat, wann Modelle entladen wurden, wo ein Fehler passiert ist. Der Grund steht meist in Worten da, nicht als Code. Die Datei wächst nicht endlos: Altes wird von Neuem ersetzt.</td></tr>" +
			"<tr><td>config.json neu einlesen</td><td>Alle Einstellungen liegen in einer Textdatei neben der App. Haben Sie sie von Hand bearbeitet oder von einem anderen Rechner mitgebracht, übernimmt diese Schaltfläche die Änderungen ohne Neustart.</td></tr>" +
			"<tr><td>Einstellungen zurücksetzen</td><td>Stellt alles so her wie nach der Installation. Heruntergeladene Modelle und der Verlauf bleiben, wo sie sind: Gelöscht werden nur die Einstellungen.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Erkennungsserver</p>" +
			"<p>Die Sprache verarbeitet ein eigenes kleines Programm. Normalerweise liegt es neben der App und startet von selbst, und Sie müssen nicht daran denken. Es lässt sich aber auch auf einem anderen Rechner betreiben: zum Beispiel auf dem Rechner zu Hause mit einer starken Grafikkarte, während Sie auf einem leichten Laptop diktieren. Gewählt wird mit der Markierung auf einer Karte.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"srccard on\"><h3 class=\"srchead\"><span class=\"hpick on\"></span>Auf diesem Rechner</h3><div class=\"sum\"><div class=\"sumrow\"><span class=\"sumk\">CPU-Threads</span><span class=\"sumv\">4</span></div><div class=\"sumrow\"><span class=\"sumk\">Autostart</span><span class=\"sumv\">ein</span></div><div class=\"sumrow\"><span class=\"sumk\">Port</span><span class=\"sumv\">8910</span></div><div class=\"sumrow\"><span class=\"sumk\">Datei</span><span class=\"sumv off\">whisper-server.exe neben der App</span></div></div><div class=\"acts\"><button type=\"button\" class=\"mini\" tabindex=\"-1\">Bearbeiten</button></div></div>" +
			"<div class=\"hcap\">die gewählte Karte ist hervorgehoben</div>" +
			"</div>" +
			"<p>Die Schaltfläche „Bearbeiten“ öffnet ein Fenster mit vier Einstellungen. Alle haben Standardwerte, und fast immer können Sie sie in Ruhe lassen.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>CPU-Threads</td><td>Wie viele Prozessorkerne die Erkennung bekommt. Mehr Kerne heißt schneller, aber nur bis zu einer Grenze: Darüber bringt es nichts mehr, und andere Programme fangen an zu ruckeln.</td></tr>" +
			"<tr><td>whisper-server automatisch starten</td><td>Die App startet den Erkenner selbst. Ausschalten lohnt sich nur in einem Fall: wenn Sie ihn von Hand starten und nicht wollen, dass die App sich einmischt.</td></tr>" +
			"<tr><td>Port</td><td>Die Nummer, über die die App innerhalb Ihres eigenen Rechners mit dem Erkenner spricht. Von außen ist sie nicht sichtbar. Ändern müssen Sie sie nur, wenn ein anderes Programm diese Nummer belegt hat.</td></tr>" +
			"<tr><td>Pfad zu whisper-server</td><td>Wo der Erkenner liegt. Wird automatisch ausgefüllt. Einen eigenen Pfad einzutragen lohnt sich nur, wenn Sie ihn bewusst woandershin gelegt haben: Sonst startet das Diktat nicht mehr, sobald Sie den Ordner verschieben.</td></tr>" +
			"</table>" +
			"<p>Die zweite Karte hat nur eine Einstellung: die Adresse des Rechners im Netzwerk, zum Beispiel <code>http://192.168.1.50:8080</code>. Bedenken Sie: In dieser Variante geht die aufgenommene Stimme an diesen Rechner, und über eine gewöhnliche Adresse wird sie unverschlüsselt übertragen. Im Heimnetz ist das in Ordnung, über das Internet arbeitet man so besser nicht. Die Schaltfläche „Verbindung testen“ auf dieser Karte prüft, ob der andere Rechner antwortet.</p>" +
			"<div class=\"hbad\">Ist „Auf einem anderen Rechner“ gewählt, aber keine Adresse eingetragen, und wird Ihre Sprache von Whisper bedient, funktioniert das Diktat nicht. Die App meldet das mit einer roten Karte auf „Status“, einer roten Markierung neben „System“ und einer Zeile unten im Fenster.</div>" +
			"<p class=\"wh\" id=\"s-library\">Die Registerkarte „Modelle“</p>" +
			"<p>Hier sind alle Modelle der App versammelt: die bereits auf dem Rechner und die, die sich herunterladen lassen. Auf den anderen Registerkarten wird ein Modell nur aus den installierten gewählt.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Installierte Modelle</td><td>Jedes Modell ist eine Zeile: der Name, wofür es gerade verwendet wird, Genauigkeit und Tempo, die Größe. Ein Modell im Speicher trägt die Plakette „im Speicher“ und ein Entladen-Symbol: bei einem Erkennungsmodell entlädt es die Erkennung, bei einem Editor-Modell nur dieses. Das Kreuz löscht ein Modell, doch zuerst fragt die App, und die Frage sagt, was danach geschieht. Ein Modell, das nirgends verwendet wird, wird einfach gelöscht. Die Sprachen, die ein Modell bedient hat, gehen an das Modell von „Automatisch“ über; ist dieses nicht auf dem Rechner, warnt die Frage, dass das Diktat in diesen Sprachen erst wieder funktioniert, wenn Sie es herunterladen. Wird das Modell von „Automatisch“ selbst gelöscht, wechselt „Automatisch“ zu einem anderen installierten Modell, und gibt es keines, funktioniert das Diktat erst, wenn Sie ein neues herunterladen. Ein unbenutztes Modell zeigt eine Plakette, die dorthin führt, wo es eingeschaltet wird.</td></tr>" +
			"<tr><td>Modelle zum Herunterladen</td><td>Erkennungsmodelle für Diktat und Untertitel, Übersetzungsmodelle für Untertitel und das Modell Horizon Punctuation Small, das für „Ganze Sätze übersetzen“ das Satzende erkennt. Ein Übersetzungsmodell zeigt, wie viel Grafikspeicher es belegt und ob es auf die Grafikkarte passt; eines, das nicht passt, lässt sich nicht herunterladen. Die Plakette „Nutzungsbedingungen“ öffnet die Bedingungen genau dieses Modells. Der Pfeil lädt ein Modell herunter, das Kreuz bricht den Download ab; ein heruntergeladenes Modell wandert zu „Installierte Modelle“.</td></tr>" +
			"<tr><td>Suche auf Hugging Face</td><td>Bearbeitungsmodelle für die Nachbearbeitung. Geben Sie einen Namen ein und drücken Sie Enter oder die Lupe; das Kreuz leert die Suche. Ein heruntergeladenes Modell erscheint unter den installierten, eingeschaltet wird es auf der Registerkarte „Nachbearbeitung“.</td></tr>" +
			"<tr><td>Eigenes Modell</td><td>Haben Sie ein eigenes Erkennungsmodell, legen Sie es in den Modellordner und starten Sie die App neu: Es erscheint in den Listen der Sprachen, die es versteht. Die Schaltfläche „Ordner öffnen“ öffnet den Modellordner; der Block zeigt auch, welche Dateien Whisper und sherpa-onnx brauchen.</td></tr>" +
			"<tr><td>Modelle bei Leerlauf entladen</td><td>Gab es die gewählte Zeit lang — 5, 10 oder 30 Minuten oder eine Stunde — weder Diktat noch Untertitel, entlädt das Programm alle geladenen Modelle aus dem Speicher: die Erkennung und das Editor-Modell. Das ist dasselbe wie die Schaltfläche „Entladen“ auf „Status“: das nächste Diktat wird sofort aufgenommen, das Modell lädt währenddessen, und der Text erscheint ein paar Sekunden später. Standardmäßig bleiben die Modelle geladen.</td></tr>" +
			"<tr><td>Installierte Modelle prüfen</td><td>Vergleicht die heruntergeladenen Dateien mit Referenz-Prüfsummen. Nützlich, wenn die Verbindung beim Herunterladen abgebrochen ist; ein beschädigtes Modell muss gelöscht und neu geladen werden.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-mic\">Die Registerkarte „Mikrofon“</p>" +
			"<p>Mehr als die Hälfte der missglückten Diktate liegt nicht am Modell und nicht an den Einstellungen, sondern am Mikrofon: Es wird das falsche abgehört, oder Sie sind kaum zu hören. Auf dieser Registerkarte finden Sie alles, um das in einer halben Minute zu prüfen.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Mikrofon</td><td>Welches Gerät abgehört wird. Die Variante „Systemstandard“ bedeutet „dasselbe, was in Windows gewählt ist“. Das ist praktisch, wenn Sie mal mit, mal ohne Headset arbeiten: Die App folgt dem System von selbst.</td></tr>" +
			"<tr><td>Liste aktualisieren</td><td>Nötig, wenn Sie das Headset erst nach dem Start der App angeschlossen haben: Die Liste wird neu eingelesen.</td></tr>" +
			"<tr><td>Eingangspegel</td><td>Ein Balken, der live mitläuft. Sagen Sie etwas, und die Balken sollten sich deutlich bewegen. Tun sie es nicht, ist das Mikrofon in Windows stummgeschaltet oder das falsche gewählt.</td></tr>" +
			"<tr><td>Mikrofon prüfen</td><td>Drei Sekunden Aufnahme und eine Auswertung in einfachen Worten: ob es laut genug ist, ob es übersteuert (wenn der Ton bei einem zu nahen Mikrofon „knarzt“) und ob überhaupt Sprache zu hören ist. Sie startet mit der Schaltfläche „Test“.</td></tr>" +
			"<tr><td>Tonsignale der Aufnahme</td><td>Ein kurzer Ton am Anfang und am Ende der Aufnahme. Besonders nützlich, wenn Sie die Leiste ausgeschaltet haben: Dann hören Sie wenigstens, dass die Aufnahme begonnen hat.</td></tr>" +
			"<tr><td>Signalton</td><td>Welcher Ton genau: Windows-Stimme, Glöckchen, Marimba und noch ein paar weitere. Die Schaltfläche daneben spielt den gewählten ab, damit Sie nicht anhand des Namens raten müssen.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-hist\">Die Registerkarte „Verlauf“</p>" +
			"<p>Der Verlauf ist eine Liste dessen, was Sie diktiert haben. Nur Text: Die Stimme wird nirgends und niemals gespeichert. Standardmäßig ist er ausgeschaltet, und das mit Absicht: In Diktate gerät oft Persönliches.</p>" +
			"<p>Einschalten lohnt sich, wenn Sie schon einmal in so einer Lage waren: Sie haben Text ins falsche Fenster eingefügt, und er war weg; Sie müssen einen langen Satz wiederholen; Sie möchten finden, was Sie gestern diktiert haben, und es noch einmal senden.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Wie lange aufbewahren</label><span class=\"hnum\"><span class=\"hfld\">7</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span><span class=\"hfld\">Tage</span></div>" +
			"<div class=\"hrow\"><label>Wie viele Einträge aufbewahren</label><span class=\"hnum\"><span class=\"hfld\">200</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span></div>" +
			"<div class=\"hcap\">die Frist lässt sich in Minuten, Stunden oder Tagen angeben, mit jeder beliebigen Zahl</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Verlauf der Diktate führen</td><td>Der Hauptschalter. Ausgeschaltet kommen keine neuen Einträge mehr hinzu, und die alten werden gelöscht.</td></tr>" +
			"<tr><td>Wie lange aufbewahren</td><td>Nach welcher Zeit ein Eintrag von selbst verschwindet. Sie können fünf Minuten einstellen, wenn Sie den Verlauf nur für den Fall „an der falschen Stelle eingefügt“ brauchen, oder auch dreißig Tage.</td></tr>" +
			"<tr><td>Wie viele Einträge aufbewahren</td><td>Eine zweite Grenze, nach Anzahl. Sie wirkt zusammen mit der ersten: Was zuerst erreicht ist, greift. Bei „7 Tage und höchstens 50“ verdrängt der einundfünfzigste Eintrag den ältesten, auch wenn die Woche noch nicht um ist.</td></tr>" +
			"<tr><td>Aus diesen Programmen nie aufzeichnen</td><td>Eine Liste von Ausnahmen. Was Sie in diese Fenster diktieren (Bank, Passwortmanager, Arbeits-Chat), landet nicht im Verlauf, das Diktat selbst funktioniert wie gewohnt. Ein Programm können Sie aus der Liste der geöffneten Fenster wählen, ohne nach seinem Dateinamen zu suchen. Die Schaltfläche „Programm hinzufügen“ öffnet ein Fenster: Schreiben Sie den Namen des Programms, etwa keepass.exe, oder wählen Sie es unter den gerade geöffneten.</td></tr>" +
			"</table>" +
			"<p>Mit jedem Eintrag können Sie vier Dinge tun. <b>Kopieren</b>: Der Text kommt in die Zwischenablage. <b>Einfügen</b>: Die App bittet Sie zu zeigen, wohin genau. Klicken Sie in einem beliebigen Programm auf das gewünschte Feld, und der Text landet dort. <b>Löschen</b>: Entfernt diesen einen Eintrag. <b>Suchen</b>: Die Suche geht sowohl durch den Text als auch durch den Programmnamen. Die Schaltfläche „Leeren“ löscht alles auf einmal und fragt deshalb nach einer Bestätigung.</p>" +
			"<p class=\"hdim\">Rechts an jedem Eintrag steht, wann er verschwindet, etwa „bis 7. Sept.“, und am letzten Tag wird diese Angabe gelb.</p>" +
			"<p class=\"wh\" id=\"s-dict\">Die Registerkarte „Steuerung & Verhalten“</p>" +
			"<p>Wie das Diktat startet und wie der Text ins Feld kommt. Hierher kommt man, wenn etwas nicht so läuft, wie man möchte: Die Tasten sind unbequem, der Text erscheint nicht, Enter wird von selbst gedrückt.</p>" +
			"<p class=\"hsub\">Tasten</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Tastenkürzel</td><td>Drücken Sie „Ändern…“ und halten Sie, was Ihnen bequem ist. Die App fängt diese Kombination im ganzen System ab, nehmen Sie also keine, die schon belegt ist, etwa Strg+C. Am seltensten belegt sind Kombinationen mit der Windows-Taste. Eine Sprache kann auch ein eigenes Kürzel haben; es wird auf der Registerkarte „Sprachen“ vergeben.</td></tr>" +
			"<tr><td>Modus</td><td>Bei „halten“ wird aufgenommen, solange die Tasten gedrückt sind: Loslassen, und der Satz geht in die Verarbeitung. Bei „umschalten“ startet der erste Druck die Aufnahme, der zweite beendet sie. Der zweite Modus eignet sich für lange Monologe, wenn die Hand vom Halten der Tasten müde wird.</td></tr>" +
			"<tr><td>Bei Stille beenden</td><td>Nur im Modus „umschalten“. Sobald Sie etwas gesagt haben, beendet eine Pause von der Länge, die unter „Pause vor dem Beenden, ms“ eingestellt ist, die Aufnahme von selbst, als hätten Sie das Tastenkürzel erneut gedrückt, und die Leiste zeigt „Bei Stille beendet“. Vor Ihren ersten Worten endet die Aufnahme nie, Sie können also nach dem Drücken in Ruhe Ihre Gedanken sammeln; sagen Sie gar nichts, beendet sie trotzdem die Grenze „Max. Aufnahme, s“. Ist „Enter nach dem Einfügen drücken (Auto-Senden)“ eingeschaltet, schickt eine Pause die Nachricht ab: Wählen Sie dann eine längere Pause.</td></tr>" +
			"<tr><td>Min. Aufnahme, ms</td><td>Wie kurz ein Druck sein muss, um als versehentlich zu gelten. Berühren Sie die Tasten nur für einen Sekundenbruchteil, bleibt die App still, statt einen Wortfetzen einzufügen.</td></tr>" +
			"<tr><td>Max. Aufnahme, s</td><td>Eine Absicherung gegen eine vergessene Taste: Die Aufnahme bricht von selbst ab, statt eine halbe Stunde lang ins Leere aufzunehmen.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Wie der Text eingefügt wird</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Enter nach dem Einfügen drücken (Auto-Senden)</td><td>Der Text wird nicht nur eingefügt, sondern gleich abgeschickt: Die Nachricht geht raus, die Suche startet. Im Messenger spart das einen Handgriff, in einer E-Mail oder einem Dokument stört es fast sicher.</td></tr>" +
			"<tr><td>Zwischenablage nach Einfügen wiederherstellen</td><td>Das Einfügen läuft über die Zwischenablage, und die App legt zurück, was dort lag: ein Bild, eine Datei, ein kopiertes Stück Text. Lassen Sie es eingeschaltet, wenn Sie oft etwas kopieren und es nicht verlieren wollen.</td></tr>" +
			"<tr><td>Zeichenweise Eingabe (für Felder ohne Einfügen)</td><td>Statt den Text in einem Stück einzufügen, tippt die App ihn ein, als würden Sie selbst schreiben. Das ist langsamer, hilft aber dort, wo Einfügen aus der Zwischenablage gesperrt ist: in manchen Bankformularen, Terminals, alten Programmen.</td></tr>" +
			"<tr><td>Verzögerung vor dem Einfügen</td><td>Eine kleine Pause, bevor der Text an das Fenster geht. Selten nötig: Manchmal nimmt ein Programm den Text nicht schnell genug an, und der Anfang des Satzes geht verloren.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Bildschirmanzeige</p>" +
			"<p>Hier legen Sie fest, ob die Leiste überhaupt erscheint und wo genau.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Leiste anzeigen</td><td>Schalten Sie sie aus, wenn sie stört oder Ihnen die Tonsignale genügen.</td></tr>" +
			"<tr><td>Wo die Leiste erscheint</td><td>Ein Schema des Bildschirms mit neun Plätzen: Klicken Sie auf die Ecke, in der die Leiste nicht stört.</td></tr>" +
			"<tr><td>Am Cursor</td><td>Die Leiste erscheint neben der Stelle, an der Sie diktieren. Meldet das Programm nicht, wo der Cursor steht, erscheint sie neben dem Mauszeiger.</td></tr>" +
			"<tr><td>Eigener Platz</td><td>Die Leiste lässt sich einfach mit der Maus verschieben, und sie merkt sich die Stelle.</td></tr>" +
			"<tr><td>Bildschirm</td><td>Auf welchem Monitor sie erscheint, wenn es mehrere gibt.</td></tr>" +
			"<tr><td>Erkannten Text anzeigen</td><td>Nach dem Einfügen zeigt die Leiste den Satz selbst statt der Zeichenzahl. Praktisch zum Kontrollieren, aber den Satz sieht dann auch jeder, der auf Ihren Bildschirm schaut.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-models\">Die Registerkarte „Sprachen“</p>" +
			"<p>Hier sagen Sie, in welcher Sprache Sie diktieren werden, und die App entscheidet, womit sie das erkennt. Es gibt mehrere Modelle: Die einen sind schnell, die anderen genau, wieder andere kennen seltene Sprachen.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Sprache der Rede</td><td>Die Sprache, in der Sie sprechen. Sprechen Sie mehrere, wählen Sie „Automatisch“: Das Modell findet es selbst heraus, wenn auch etwas langsamer und etwas ungenauer, als wenn die Sprache ausdrücklich genannt ist.</td></tr>" +
			"<tr><td>Welches Modell für welche Sprache</td><td>Klicken Sie auf eine Sprache, und es öffnet sich eine Liste der installierten Modelle, die sie beherrschen, mit einer Bewertung von Tempo und Genauigkeit und ihrem Speicherbedarf. Ist das empfohlene Modell noch nicht heruntergeladen, steht es zuletzt: Schalten Sie es ein, und die App bietet an, es herunterzuladen. Weitere Modelle werden auf der Registerkarte „Modelle“ heruntergeladen. So kann eine Sprache ein schnelles Modell behalten, während eine andere ein genaues bekommt. Die gesonderte Zeile „Automatisch“ gilt für alle: Ihr Modell bedient jede Sprache, der kein eigenes zugewiesen ist, und diese Sprachen stehen grau in der Liste. Dasselbe Modell erkennt auch, welche Sprache gesprochen wird, wenn keine Sprache der Rede gesetzt ist.</td></tr>" +
			"<tr><td>Eigenes Kürzel</td><td>In einer aufgeklappten Sprache gibt es Platz für eine eigene Tastenkombination. Halten Sie sie gedrückt, und das Diktat läuft in dieser Sprache mit ihrem Modell, ihren Ersetzungen und Regeln, egal was als Sprache der Rede eingestellt ist; das Hauptkürzel behält die oben gewählte Sprache. So diktieren Sie Englisch mit einer Kombination und Ihre eigene Sprache mit einer anderen, ohne die Einstellungen zu öffnen. Während der Aufnahme zeigt die Leiste den Sprachcode. Eine Kombination darf weder das Hauptkürzel noch das einer anderen Sprache wiederholen.</td></tr>" +
			"</table>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Russisch<span class=\"hs\">GigaAM v3 · Genauigkeit 5 von 5 · Tempo 5 von 5 · 232 MB</span></label><span class=\"hchip\"><i></i>aktiv</span></div>" +
			"<div class=\"hrow\"><label>English<span class=\"hs\">wie automatische Erkennung · Nemotron 3.5</span></label><button class=\"hbtn\">Auswählen</button></div>" +
			"<div class=\"hcap\">zu sehen ist, welches Modell eine Sprache bedient und was das an Tempo und Speicherplatz kostet</div>" +
			"</div>" +
			"<p class=\"hsub\">Übersetzung</p>" +
			"<p>Manche Modelle können das Gesagte nicht nur aufschreiben, sondern gleich übersetzen: Sie sprechen in einer Sprache, und im Feld erscheint der Text in einer anderen. Übersetzt wird mit Whisper: ins Englische mit seiner eingebauten Übersetzungsfunktion, in andere Sprachen, indem man ihm die Ausgabesprache als Sprache der Rede nennt; bei weit entfernten Sprachpaaren schwankt die Qualität. Kann das gewählte Modell nicht übersetzen, erscheint neben dem Schalter eine orange Zeile: Ist Whisper installiert, bietet die Leiste an, damit zu übersetzen, sonst bleibt der Text in der Ausgangssprache.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Sprache der Textausgabe ändern</td><td>Schaltet die Übersetzung ein.</td></tr>" +
			"<tr><td>Standardsprache der Textausgabe</td><td>In welche Sprache übersetzt wird, wenn Sie nicht direkt beim Diktat eine andere gewählt haben.</td></tr>" +
			"<tr><td>Nach der Ausgabesprache fragen</td><td>Sie können auf die Frage verzichten und immer in die Standardsprache übersetzen. Sie können jedes Mal gefragt werden: Nach dem Diktat erscheinen auf der Leiste Schaltflächen mit Sprachen. Oder Sie werden mit Timeout gefragt: dieselben Schaltflächen, aber wenn Sie nicht rechtzeitig drücken, gilt die Standardsprache. Die Zeile „Timeout, Sek.“ gibt an, wie viele Sekunden die Leiste auf eine Wahl wartet, bevor sie die Standardsprache nimmt.</td></tr>" +
			"<tr><td>Sprachen im Dialog</td><td>Welche Sprachen als diese Schaltflächen erscheinen. Lassen Sie die zwei oder drei stehen, die Sie wirklich nutzen, sonst dauert das Wählen länger als das Sprechen.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-rules\">Die Registerkarte „Regeln“</p>" +
			"<p>Drei Listen, die den Text automatisch korrigieren, noch bevor er ins Fenster gelangt. Alle drei sind freiwillig: Die App funktioniert auch ohne sie bestens.</p>" +
			"<p class=\"hsub\">Satzzeichen und Großschreibung</p>" +
			"<p>Woher Punkte, Kommas und Großbuchstaben im Text kommen. Es gibt drei Möglichkeiten: <b>vom Modell</b> (das Modell setzt sie so, wie es sie gehört hat; schnell und meist ausreichend), <b>vom Bearbeitungsmodell</b> (die Zeichen setzt ein zweites Modell; sauberer, aber jedes Diktat dauert ein paar Sekunden länger) und <b>entfernen</b> (der Text kommt als durchgehende Zeile ohne Zeichen; selten nötig, etwa für ein Suchfeld).</p>" +
			"<p class=\"hsub\">Wörterbuch</p>" +
			"<p>Eine Liste von Wörtern, die das Modell meist nicht kennt: Nachnamen, Firmennamen, Fachbegriffe. Das ist kein Befehl „schreib es so“, sondern ein Hinweis: Hört das Modell etwas Ähnliches, wählt es eher Ihre Variante.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hchips\"><span class=\"hchip\">GitHub</span><span class=\"hchip\">Docker</span><span class=\"hchip\">Kubernetes</span><span class=\"hchip\">HoldToType</span></div>" +
			"<div class=\"hcap\">Wörter werden einzeln hinzugefügt und stehen als eigene Karten da</div>" +
			"</div>" +
			"<p class=\"hdim\">Das Wörterbuch lesen nur die Whisper-Modelle. Nemotron, Parakeet, GigaAM und die übrigen Modelle nehmen überhaupt keine Hinweise an: Für sie ist die Liste der Ersetzungen weiter unten das Werkzeug. Der Standardsatz an Wörtern wechselt mit der Sprache, bis Sie eigene eintragen.</p>" +
			"<p class=\"hsub\">Ersetzungen nach der Erkennung</p>" +
			"<p>Auch eine Liste von Wörtern, aber sie arbeitet anders: Das ist kein Hinweis mehr, sondern eine Garantie. Was links steht, wird zu dem, was rechts steht. Jede Ersetzung hat drei Schalter: <b>Nur ganze Wörter</b> (dann rührt „Bahn“ das Wort „Bahnhof“ nicht an, und meist ist genau das gewollt), <b>Groß-/Kleinschreibung beachten</b> (dann gelten „Go“ und „go“ als verschiedene Wörter) und <b>Sprache der Regel</b> (die Ersetzung greift nur, wenn Sie in dieser Sprache diktieren).</p>" +
			"<p class=\"hsub\">Sprachbefehle</p>" +
			"<p>Wendungen, die nicht im Text landen, sondern eine Aktion auslösen. Zeilenumbruch, neuer Absatz und eigener Text werden als ganze Wörter an jeder Stelle des Satzes erkannt. Der Abbruch und die Formbefehle wirken nur am Ende des Diktats, das Löschen nur, wenn es allein gesagt wird. Ein Formbefehl, allein gesagt, gilt für das nächste Diktat, und die Leiste zeigt „Nächste Phrase: …“.</p>" +
			"<ul>" +
			"<li><b>„neue Zeile“</b>: in eine neue Zeile wechseln;</li>" +
			"<li><b>„neuer Absatz“</b>: eine Leerzeile zwischen Absätzen lassen;</li>" +
			"<li><b>„abbrechen“</b>: den Satz verwerfen und nichts einfügen;</li>" +
			"<li><b>„lösch das“</b>: löschen, was das Programm zuletzt eingefügt hat;</li>" +
			"<li><b>„als Überschrift“</b>: ein Zeichen vor den Satz setzen, standardmäßig #, und danach eine Leerzeile;</li>" +
			"<li><b>„als Liste“</b>: den Satz an Kommas, Semikolons und am Wort „und“ in Zeilen mit einem Strich am Anfang teilen;</li>" +
			"<li><b>„großgeschrieben“</b>: den Satz mit einem Großbuchstaben beginnen;</li>" +
			"<li><b>„in Anführungszeichen“</b>: den Satz in Anführungszeichen setzen;</li>" +
			"<li><b>„ohne Punkt“</b>: den Punkt am Ende weglassen;</li>" +
			"<li><b>eigener Befehl</b>: einen vorbereiteten Text einfügen, etwa eine Signatur, eine Adresse oder eine Standardantwort.</li>" +
			"</ul>" +
			"<p>Das Löschen entfernt nur, was das Programm selbst zuletzt eingefügt hat, und nur, wenn seitdem nichts getippt oder geklickt wurde, das Fenster dasselbe ist, der Text keine Zeilenumbrüche hatte, nicht mit Enter gesendet wurde und höchstens fünf Minuten alt ist. Text, der schon im Fenster stand, wird nie angefasst.</p>" +
			"<p class=\"hdim\">Die Schaltfläche „Wort hinzufügen“ öffnet ein Feld, in das sich mehrere Wörter auf einmal schreiben lassen, durch Kommas getrennt; Wörter, die schon im Wörterbuch stehen, werden übersprungen. „Ersetzung hinzufügen“ öffnet ein Fenster, in dem Sie schreiben, was zu hören ist und was daraus werden soll, und die drei Schalter wählen. „Befehl hinzufügen“ öffnet ein Fenster mit der Phrase, einer Aktion aus einer Liste und, für einen eigenen Befehl, dem Text, den er einfügt.</p>" +
			"<p class=\"wh\" id=\"s-post\">Die Registerkarte „Nachbearbeitung“</p>" +
			"<p>Die Nachbearbeitung ist ein zweites Modell, das den erkannten Text nach Ihrer Anweisung umschreibt. Zum Beispiel: „entferne Füllwörter und Wiederholungen“, „mach daraus eine geschäftliche E-Mail“, „mach daraus eine Liste“. Die Anweisung wird in gewöhnlichen Worten geschrieben und heißt Prompt.</p>" +
			"<p>Standardmäßig ist sie ausgeschaltet, und zwar aus diesem Grund: Sie ist der einzige Schritt, der das Diktat spürbar verlangsamt. Statt ein, zwei Sekunden dauert das Einfügen mehrere Sekunden, auf einem schwachen Rechner auch zehn.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Nachbearbeitung einschalten</td><td>Der Hauptschalter. Solange er aus ist, funktioniert der Rest der Registerkarte nicht, und der Text wird so eingefügt, wie er erkannt wurde.</td></tr>" +
			"<tr><td>Modell · Lokal</td><td>Ein Editor, der auf Ihrem Rechner läuft. Nichts verlässt den Rechner, aber er braucht Speicher: Solche Modelle sind ab einem Gigabyte groß. Das Modell wird aus einer Liste der installierten gewählt; ein anderes suchen und herunterladen oder ein unnötiges löschen Sie auf der Registerkarte „Modelle“.</td></tr>" +
			"<tr><td>Modell · Externer Server</td><td>Statt Ihres eigenen Modells geht der Text an einen fremden Dienst: OpenAI, Groq oder Ihren eigenen Server. Schneller und klüger, aber der Text verlässt den Rechner. Der Zugriffsschlüssel wird verschlüsselt gespeichert, und die Schaltfläche „Verbindung testen“ prüft, ob Adresse und Schlüssel funktionieren. Die Schaltfläche „Einrichten“ öffnet ein Fenster mit Adresse, Modell und Schlüssel, und „Löschen“ löscht sie.</td></tr>" +
			"<tr><td>Prompts</td><td>Ihre Anweisungen an den Editor. Die angehakten werden der Reihe nach von oben nach unten angewendet: erst zum Beispiel das Aufräumen, dann der Geschäftsstil. Ist nichts angehakt, tut die Nachbearbeitung nichts, und die App warnt davor mit einer gelben Zeile. Die Schaltfläche „Hinzufügen“ öffnet ein Fenster, in das Sie den Namen eines neuen Prompts und seinen Text schreiben.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Die Stimme geht nie an einen externen Server, nur der erkannte Text. Aber der geht eben hin, also schalten Sie das bewusst ein.</div>" +
			"<p>Jeder Prompt hat einen <b>Namen</b> (unter ihm erscheint er während der Arbeit auf der Leiste), den <b>Text der Anweisung</b> in gewöhnlichen Worten, ein optionales <b>eigenes Tastenkürzel</b> (ein Diktat damit schickt den Satz nur durch diesen Prompt und lässt die anderen aus) und einen <b>Test</b>: ein Feld, in das Sie einen Satz eintippen und sehen können, was herauskommt, ohne etwas zu diktieren.</p>" +
			"<p class=\"wh\" id=\"s-subs\">Die Registerkarte „Untertitel & Übersetzung“</p>" +
			"<p>Untertitel schreiben mit, was der Computer abspielt – ein Gespräch, ein Video, einen Vortrag – und zeigen die Worte in einem kleinen Fenster, das über allen anderen Fenstern bleibt. Es ist dieselbe Erkennung wie beim Diktieren, nur kommt der Ton aus den Lautsprechern statt vom Mikrofon, und das Diktieren funktioniert weiter, während Untertitel laufen. Die eigenen Töne der App werden nicht mitgeschrieben.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"lays\"><div class=\"srccard lay on\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"188.50\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"91.83\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"2.92\" y=\"38.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"116.50\" y=\"36.50\" width=\"18\" height=\"4\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick on\"></span>in zwei Zeilen</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"107.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"77.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"97.99\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"51.30\" width=\"58.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"130.67\" y=\"19.87\" width=\"92.53\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"30.35\" width=\"108.72\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"40.83\" width=\"69.40\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"51.30\" width=\"83.28\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"126.00\" y=\"15.00\" width=\"1.00\" height=\"42.08\" style=\"fill:var(--line)\"/><rect x=\"124.50\" y=\"28.59\" width=\"4\" height=\"18\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>in zwei Spalten</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"30.35\" width=\"174.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"40.83\" width=\"203.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>nur Übersetzung</span></div></div>" +
			"<div class=\"hcap\">das Untertitelfenster mit Übersetzung: in zwei Zeilen, in zwei Spalten und nur Übersetzung</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Untertitel starten</td><td>Startet und beendet sie. Die Zeile daneben sagt, was gerade passiert: aus, Modell wird geladen, es wird zugehört oder die Erkennung startet neu. Dasselbe tun das Tray-Menü, ein eigenes Tastenkürzel und das Kreuz am Fenster.</td></tr>" +
			"<tr><td>Tastenkürzel</td><td>Startet und beendet die Untertitel aus jedem Fenster. Es startet nie ein Diktat und darf kein anderes Kürzel wiederholen.</td></tr>" +
			"<tr><td>Was die Untertitel hören</td><td>„Gesamter Ton des Computers“ — die Untertitel hören alles, was der Computer abspielt, wie bisher. „Gewählte Programme“ — nur die Programme, die Sie in der Liste „Programme mit Ton“ einschalten, etwa ein Gespräch ohne Musik und Benachrichtigungen. Die Liste zeigt die Programme, die gerade Ton haben, und die früher gewählten, auch wenn sie nicht laufen; jedes mit seinem Symbol, seinem Zustand — „spielt Ton ab“, „still“ oder „nicht gestartet“ — und einer Pegelanzeige: hell bei den eingeschalteten, matt bei denen, die zwar klingen, aber von den Untertiteln nicht gehört werden. Mehrere Programme können gleichzeitig eingeschaltet sein, „Aktualisieren“ liest die Liste neu. Gewählt wird immer das ganze Programm mit allen seinen Prozessen, ein einzelner Browser-Tab lässt sich also nicht abtrennen. Ein Programm, das aus einem gewählten heraus gestartet wurde, kann zusammen mit ihm zu hören sein: Windows gibt den Ton eines Programms zusammen mit dem Ton der Programme heraus, die es gestartet hat. Spielt keines der eingeschalteten Programme Ton ab und ist das Mikrofon aus, warten die Untertitel und sagen das, statt von selbst auf den gesamten Ton umzuschalten; Programme, die zu klingen beginnen oder aufhören, werden ohne Neustart aufgenommen. Kann Windows den Ton einzelner Programme nicht herausgeben, ist diese Karte nicht verfügbar und die Untertitel hören den gesamten Ton.</td></tr>" +
			"<tr><td>Auch mein Mikrofon hören</td><td>Fügt dem gewählten Ton das Mikrofon hinzu, das für das Diktat gewählt ist; das Diktat selbst funktioniert wie gewohnt. Ihre Sprache geht dorthin, wohin auch die übrigen Untertitel gehen: ins Untertitelfenster, in die Übersetzung — auch an einen externen Übersetzungsserver, wenn dieser gewählt ist — und in die Mitschrift, wenn sie gespeichert wird. Nutzen Sie Kopfhörer, sonst hört das Mikrofon die anderen ein zweites Mal. Lässt sich das Mikrofon nicht öffnen, laufen die Untertitel ohne es weiter und das Protokoll nennt den Grund. Solange das Mikrofon zu hören ist, warten die Untertitel nicht auf stille Programme: die Zeile unter ihrem Titel sagt, dass sie das Mikrofon hören und die gewählten Programme noch still sind.</td></tr>" +
			"<tr><td>Sprache der Rede</td><td>Die Sprache dessen, was Sie hören, getrennt von der Diktiersprache. Das Modell ist das, das diese Sprache auf der Registerkarte „Sprachen“ hat. Ein Streaming-Modell schreibt die Wörter schon beim Sprechen, die anderen jeden Satz nach seinem Ende. Ein Whisper-Modell braucht auf dem Prozessor viele Sekunden pro Satz, sein Text hinkt der Rede deutlich hinterher; aufgestaute Sätze gehen gemeinsam an das Modell und kommen als eine Zeile heraus. Ist das Modell dieser Sprache nicht installiert oder würde es weit hinterherhinken, erscheint daneben die Schaltfläche „„Sprachen“ öffnen“.</td></tr>" +
			"<tr><td>Übersetzung</td><td>Der Schalter in der Überschrift schaltet die Übersetzung ein, „Sprache der Übersetzung“ wählt die Sprache. Mit Übersetzung hat das Fenster zwei Teile: oben in blasserer Farbe das Gesagte, unten die Übersetzung; die Grenze dazwischen lässt sich mit der Maus ziehen, und „Textzeilen“ gilt dann für jeden Teil. Der Fenstertitel sagt „Übersetzung“ und die Sprachen, etwa EN → RU. Die Rede wird schon beim Sprechen in Satzteile geschnitten, und jeder Satzteil geht sofort zur Übersetzung; der Übersetzer bekommt die vorigen Satzteile mit, sodass ein zerteilter Satz zusammenhängend übersetzt wird. Ein Satzteil, der sich nicht übersetzen ließ, wird so gezeigt, wie er gehört wurde. Ist die Übersetzung an, aber nichts kann übersetzen, sagt eine Zeile unter der Überschrift „Übersetzung“, warum — es ist die einzige Stelle der Registerkarte, die sagt, dass das Fenster den Text ohne Übersetzung zeigt. Die Übersetzung wird als eigene Datei neben der Mitschrift gespeichert. Der Übersetzer wird im Block „Übersetzer“ darunter mit einer der drei Karten gewählt; das Programm wechselt ihn nie von selbst.</td></tr>" +
			"<tr><td>Ganze Sätze übersetzen</td><td>Schneidet die Sprache für die Übersetzung nicht an Pausen, sondern an Satzenden: Ein kleines Interpunktionsmodell auf dem Prozessor erkennt am Sinn, wo ein Satz endet, und der Übersetzer bekommt den ganzen Satz; deshalb kommt die Übersetzung etwas später. Dauert ein Satz länger als acht Sekunden, zeigen der Übersetzer „Hochwertig“ und der externe Server zuerst einen Entwurf der Übersetzung des bisher Gesagten, und wenn der Satz endet, ersetzt ihn die Übersetzung des ganzen Satzes; nur diese kommt in die Mitschrift. Dafür braucht es das Modell Horizon Punctuation Small, 289 MB. Solange es fehlt, steht in der Zeile „Dafür gibt es noch kein Modell.“ mit einer Schaltfläche, die das Modell herunterlädt und die Einstellung danach selbst einschaltet; während des Downloads sind die Prozent und ein Kreuz zu sehen, das ihn abbricht. Gelöscht wird das Modell auf der Registerkarte „Modelle“. Ohne das Modell oder wenn es nicht mehr antwortet, wird die Sprache wie bisher an Pausen geschnitten.</td></tr>" +
			"<tr><td>Hochwertig</td><td>Ein Übersetzungsmodell auf der Grafikkarte: es übersetzt am besten, Satzteil für Satzteil, einen Moment nach der Sprache. Das Thema des Gesprächs und seine Fachbegriffe erkennt der Übersetzer selbst – aus dem, was schon gesagt wurde – und übersetzt die Begriffe das ganze Gespräch über gleich. Darunter zeigt die Karte die heruntergeladenen Übersetzungsmodelle als dieselben Karten wie die Modelle auf der Registerkarte „Sprachen“: Name, Balken für Genauigkeit und Tempo, wie viel Grafikspeicher es braucht und wie viel Platz es auf der Festplatte belegt. Es übersetzt das Modell, dessen Schalter an ist; zum Wechseln schalten Sie ein anderes ein. Wir empfehlen Gemma 4 E4B: es ist genauer bei Fachbegriffen. Ein Modell, das nicht auf die Grafikkarte passt oder noch lädt, lässt sich nicht wählen: seine Karte sagt, warum, oder zeigt den Fortschritt und ein Kreuz, das den Download abbricht. Eine eigene .gguf-Datei aus dem Ordner models steht ebenfalls in der Liste, ist aber nicht geprüft, und die Übersetzung damit klappt vielleicht nicht. Weitere Modelle werden auf der Registerkarte „Modelle“ heruntergeladen und gelöscht; die Plakette unter der Liste führt dorthin. Gibt es noch kein Modell, bietet die Karte an, das empfohlene herunterzuladen; passt es nicht auf Ihre Grafikkarte, sagt sie stattdessen, warum. Das Modell wird auf die Grafikkarte geladen, wenn die Untertitel starten, und verlässt sie, wenn sie enden; wechseln Sie das Modell während der Untertitel, wird das neue geladen, und die Sätze warten darauf.</td></tr>" +
			"<tr><td>Schnell</td><td>Eine leichte Übersetzungs-Engine auf dem Prozessor: ein Satzteil dauert wenige Hundertstelsekunden, und die Übersetzung ist wörtlicher als die des Modells. Sie braucht Sprachpakete von je etwa 35 MB. Die Zeile „Sprachpakete“ zeigt die hinzugefügten Paare, etwa English → Русский; „Paket hinzufügen“ öffnet die Liste der Paare in die aktuelle Sprache der Übersetzung mit der Größe dessen, was noch herunterzuladen ist, und ein Klick auf ein Paar startet den Download. Pakete gibt es nur von und nach Englisch, daher werden andere Paare in zwei Schritten über Englisch übersetzt und brauchen beide Pakete; ein gemeinsames Paket wird einmal heruntergeladen. Das Kreuz neben einem Paar bricht den Download ab oder entfernt beim zweiten Klick das Paar samt den Paketen, die kein anderes Paar braucht. Wird die Sprache der Rede automatisch erkannt, geschieht das an den ersten Wörtern, und übersetzt wird Sprache, für die es ein Paket gibt.</td></tr>" +
			"<tr><td>Externer Server</td><td>Derselbe Server wie auf der Registerkarte „Nachbearbeitung“: OpenAI, Groq, eigenes vLLM — alles mit kompatibler API. Er wird in dieser Karte genauso eingerichtet und geprüft wie dort, und eine Änderung an einer Stelle zeigt sich an der anderen; das Einrichten hier schaltet den Server nicht für die Nachbearbeitung ein. Jeder fertige Satzteil der Untertitel geht an diesen Server; Ton verlässt den Rechner nie. Die Schaltflächen „Verbindung testen“, „Löschen“ und „Einrichten“ arbeiten wie auf der Registerkarte „Nachbearbeitung“.</td></tr>" +
			"<tr><td>Untertitelfenster</td><td>Wo es steht, wie groß es ist und wie groß die Schrift ist. „Anordnung“ stellt die zwei Teile des Fensters mit Übersetzung übereinander – „in zwei Zeilen“ – oder nebeneinander, „in zwei Spalten“: links das Gehörte, rechts die Übersetzung; auch die Grenze zwischen den Spalten lässt sich mit der Maus ziehen, und jede Spalte nimmt die ganze Höhe des Fensters ein, hat also doppelt so viele Zeilen. Ohne Übersetzung bewirken die Karten nichts. Die dritte Karte, „nur Übersetzung“, blendet das Gehörte aus: das Fenster teilt sich nicht und zeigt nur die Übersetzung, die Mitschrift wird wie bisher geschrieben. „Textgröße“ wird mit einer von drei Kacheln mit Buchstaben gewählt; daneben steht, welche Größe gewählt ist. Der Platz wird auf dem Bildschirmbild gewählt, wie bei der Diktierleiste: Ein Klick auf einen der neun Plätze stellt das Fenster dorthin, und mit „Eigener Platz“ kann es überall stehen, indem Sie die Markierung im Bild oder das Fenster selbst ziehen; bei mehreren Monitoren lässt sich der Bildschirm wählen. Die Größe ändern Sie mit der Maus an Rändern und Ecken; die Höhe rastet auf ganze Zeilen ein, Breite und Zeilenzahl werden für jede Bildschirmauflösung gemerkt. „Textzeilen“ gilt, wo noch keine Größe festgelegt ist, und „Größe zurücksetzen“ vergisst die festgelegten. Das Mausrad über dem Fenster blättert den Text um drei Zeilen je Raste zurück; während Sie Älteres lesen, verschiebt neuer Text es nicht, und die Markierung „zum Neuesten ↓“ im Titel führt zur aktuellen Rede zurück. Auf der Registerkarte sind das die Zeilen: „Fenstergröße“ für die Größe und ihr Zurücksetzen, „Eigener Platz“ für einen Platz irgendwo, „Wo das Fenster erscheint“ für den Platz auf dem Bild des Bildschirms, „Bildschirm“ für den Monitor.</td></tr>" +
			"<tr><td>Mitschrift speichern</td><td>Jeder Durchlauf schreibt eine Textdatei in den Ordner transcripts neben dem Programm: eine erste Zeile mit Datum, Sprache und Modell, dann jede fertige Zeile mit der Uhrzeit, zu der sie begann. Bis die erste Zeile fertig ist, wird nichts geschrieben. Bei eingeschalteter Übersetzung trägt der Name der Mitschrift original und den Code der gesprochenen Sprache, und daneben entsteht eine zweite Datei mit translation und dem Code der Zielsprache, etwa 2026-11-12_10-18-29_original_EN.txt und 2026-11-12_10-18-29_translation_RU.txt. Die Zeile „Ordner der Mitschriften“ zeigt, wo sie liegen, und die Schaltfläche „Ordner öffnen“ öffnet diesen Ordner.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Ihre Gesprächspartner sollten wissen, dass ihre Worte mitgeschrieben werden.</div>" +
			"<p class=\"wh\" id=\"s-meet\">Die Registerkarte „Zusammenfassungen“</p>" +
			"<p>Eine Besprechung ist ein Gespräch, das die Untertitel in eine Datei geschrieben haben: ein Anruf, ein Vortrag oder ein Video von mehr als einer Minute. Die Registerkarte zeigt alle, die neuesten zuerst, und die Suche über der Liste sucht nicht nur in den Zusammenfassungen, sondern auch in den Gesprächen selbst. Klicken Sie auf eine Karte, und die Besprechung öffnet sich; der Pfeil links vom Namen, Esc oder ein Klick auf „Zusammenfassungen“ im Menü führen zur Liste zurück.</p>" +
			"<p>Jede Besprechung kann eine Zusammenfassung bekommen: was besprochen wurde, was beschlossen wurde und was zu tun ist. Die Einstellungen dazu stehen unter der Liste, im Block „Zusammenfassung“.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Zusammenfassung schreiben</td><td>Die Schaltfläche auf der Karte einer Besprechung und darin. Fehlt das Modell noch, fragt die App, ob sie es herunterladen soll, und schreibt die Zusammenfassung, sobald das Modell bereit ist. Mehrere Besprechungen stehen in einer Warteschlange, das Kreuz neben dem Fortschritt hält die Arbeit an.</td></tr>" +
			"<tr><td>Zusammenfassung gleich nach der Besprechung schreiben</td><td>Wenn Sie die Untertitel stoppen, wird die Zusammenfassung von selbst geschrieben, falls das Gespräch länger als fünf Minuten gedauert hat. Ausgeschaltet, bis Sie es einschalten.</td></tr>" +
			"<tr><td>Sprache der Zusammenfassung</td><td>In welcher Sprache geschrieben wird, egal in welcher gesprochen wurde. Fertige Zusammenfassungen ändern sich dadurch nicht.</td></tr>" +
			"<tr><td>Kurz gesagt · Beschlossen · Zu erledigen · Offene Fragen · Worüber gesprochen wurde</td><td>Die Abschnitte der Zusammenfassung; leere fehlen. Links von einem Punkt steht die Uhrzeit, zu der darüber gesprochen wurde: Klicken Sie auf den Punkt, und das Gespräch öffnet sich an dieser Stelle.</td></tr>" +
			"<tr><td>Gespräch</td><td>Der ganze Text der Besprechung mit Uhrzeiten. Wurden die Untertitel übersetzt, zeigt ein Umschalter die Übersetzung oder das Original. Der Pfeil daneben heißt „Datei mit der Mitschrift öffnen“.</td></tr>" +
			"<tr><td>Kopieren</td><td>Legt die Zusammenfassung als Text in die Zwischenablage, für eine E-Mail oder einen Chat.</td></tr>" +
			"<tr><td>Neu schreiben</td><td>Schreibt die Zusammenfassung noch einmal und ersetzt die alte.</td></tr>" +
			"<tr><td>Besprechung löschen</td><td>Verschiebt Mitschrift, Übersetzung und Zusammenfassung in den Windows-Papierkorb. Ein USB-Stick oder ein Netzlaufwerk hat keinen Papierkorb: Dort werden die Dateien endgültig gelöscht, und die Rückfrage sagt das.</td></tr>" +
			"</table>" +
			"<p>Eine Zusammenfassung kann falsch sein: Das Modell verwechselt, wer was vorgeschlagen hat und was am Ende beschlossen wurde. Deshalb tragen die Punkte eine Uhrzeit – prüfen Sie Wichtiges im Gespräch nach. Wer spricht, weiß die App nicht: Bei einer Aufgabe steht nur dann jemand, wenn der Name laut genannt wurde.</p>" +
			"<p>Die Zusammenfassung schreibt das Modell Gemma 4 E4B auf Ihrer Grafikkarte, es braucht 4 GB ihres Speichers. Ohne eine solche Karte lassen sich Besprechungen trotzdem öffnen, durchsuchen und löschen, nur ohne Zusammenfassungen. Übersetzt Ihr Server die Untertitel, schreibt er auch die Zusammenfassung: Eine Grafikkarte ist dann nicht nötig, aber der Text des Gesprächs geht an ihn. Untertitel gehen vor: Solange sie die Grafikkarte brauchen, wartet die Zusammenfassung, und eine begonnene macht Platz und wird später von vorn geschrieben.</p>" +
			"<p>Die fertige Zusammenfassung ist eine Textdatei im Ordner transcripts neben der Mitschrift, mit dem Wort summary im Namen.</p>" +
			"<p class=\"wh\" id=\"s-stats\">Die Registerkarte „Statistik“</p>" +
			"<p>Wie viel Sie diktiert haben und wie viel Zeit das gespart hat. Das Programm speichert nur Zahlen pro Tag: Diktate, Wörter, Sekunden Sprache, Sprachen, Programme, Modelle und die Zeit der Untertitel; der Text der Diktate ist hier nicht. Die Statistik wird immer geführt, auch wenn der Verlauf ausgeschaltet ist. Wörter, die in Programme von der Liste „Aus diesen Programmen nie aufzeichnen“ auf der Registerkarte „Verlauf“ diktiert wurden, werden gezählt, landen aber unter „Andere“ und nicht unter dem Namen des Programms.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Bilanz</td><td>Der Zeitraum wird mit den Schaltflächen „Woche“, „Monat“, „Quartal“, „Halbjahr“ und „Jahr“ gewählt – die letzten 7, 30, 90, 180 und 365 Tage bis heute –, dazu „Gesamte Zeit“ und „Eigener Zeitraum“; daneben stehen seine Daten. Beim eigenen Zeitraum erscheinen die Felder „von“ und „bis“: Ein Klick öffnet einen Kalender, wählbar ist jeder Tag vom ersten Tag der Statistik bis heute, und liegt der Beginn nach dem Ende, tauscht das Programm beide. Die Wahl gilt auch für die Karte auf „Status“ und wird gespeichert. Drei Zahlen: wie viele Diktate, wie viele Wörter darin und wie viele Minuten Sie gesprochen haben. „Gespart“ ist, wie lange das Tippen dieser Wörter dauern würde, minus wie lange Sie gesprochen haben, in ganzen Minuten; die Zeile daneben zeigt beide Teile.</td></tr>" +
			"<tr><td>Wenn Sie tippen</td><td>Ihr Tipptempo, von 10 bis 150 Wörtern pro Minute, standardmäßig 40. Davon hängt nur „Gespart“ auf dieser Registerkarte und auf „Status“ ab. Dauert das Tippen nicht länger als das Sprechen, ist die Ersparnis 0, und die Zeile sagt das.</td></tr>" +
			"<tr><td>Nach Tagen</td><td>Balken mit den Wörtern des Zeitraums: bis 31 Tage nach Tagen, bis zu einem halben Jahr nach Wochen von Montag bis Sonntag, länger und für die gesamte Zeit nach Monaten; der Titel des Blocks sagt, was die Balken zeigen. Der laufende Tag, die laufende Woche oder der laufende Monat ist hervorgehoben. Zeigen Sie auf einen Balken, um Daten und Zahl zu sehen.</td></tr>" +
			"<tr><td>Sprachen</td><td>In welchen Sprachen Sie diktiert haben: Anteil und Zahl der Wörter. Wird die Sprache automatisch erkannt, bestimmt das Programm sie aus den Wörtern des Diktats selbst; gelingt das nicht, steht dort „Automatisch“.</td></tr>" +
			"<tr><td>Programme</td><td>Wohin der Text ging: die fünf Programme mit dem größten Anteil an Wörtern, unter dem Namen, den das Programm selbst angibt, etwa Google Chrome, der Rest als eine Zeile „Andere“.</td></tr>" +
			"<tr><td>Tempo</td><td>Wie lange es im Schnitt vom Loslassen der Tasten bis zum Einfügen des Textes dauert, für jedes Erkennungsmodell einzeln, und wie viele Diktate es erkannt hat.</td></tr>" +
			"<tr><td>Untertitel</td><td>Wie lange die Untertitel dem Ton zugehört haben und wie viel davon übersetzt wurde, darunter die Übersetzung nach Sprachpaaren. Der Block erscheint, wenn im Zeitraum Untertitel liefen.</td></tr>" +
			"<tr><td>Statistik zurücksetzen</td><td>Löscht alle Zahlen aller Tage. Vorher fragt das Programm nach.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\">Vor dem ersten Diktat zeigt die Registerkarte, was hier erscheinen wird, und das Tastenkürzel zum Diktieren.</p>" +
			"<p class=\"wh\" id=\"s-about\">„Über“ und „Kontakte“</p>" +
			"<p>Auf der Registerkarte „Über“ stehen eine kurze Beschreibung, was das ist und wie es aufgebaut ist, und eine Liste aller fremden Bibliotheken, aus denen die App gebaut ist, mit ihren Lizenzen. Die Namen sind anklickbar und führen zu den Seiten dieser Projekte. Dort steht auch ein Link zum Repository, in dem der Quellcode und alle Versionen liegen.</p>" +
			"<p>„Kontakte“ besteht aus drei Karten: E-Mail, Repository und eine Seite für Fehler und Ideen. Jede sagt, wofür sie da ist, und nennt die Adresse, die Sie markieren und kopieren können. Unten steht eine Schaltfläche: „Schreiben“ öffnet Ihr E-Mail-Programm mit bereits eingetragenem Empfänger, „Öffnen“ das Repository im Browser, „Melden“ die Seite für Fehler und Ideen. Das Symbol neben der E-Mail-Adresse kopiert sie.</p>" +
			"<p class=\"wh\" id=\"s-files\">Was im Ordner der App liegt</p>" +
			"<p>Die App ist portabel: Alles, was zu ihr gehört, liegt in einem Ordner und breitet sich nirgendwo sonst aus.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>config.json</td><td>Alle Ihre Einstellungen in einer Textdatei. Sie können sie auf einen anderen Rechner kopieren, um nicht alles neu einzurichten.</td></tr>" +
			"<tr><td>holdtotype.log</td><td>Das Protokoll. Der erste Ort, an dem Sie nachsehen sollten, wenn sich die App seltsam verhält.</td></tr>" +
			"<tr><td>holdtotype-history.json</td><td>Der Diktatverlauf, falls Sie ihn eingeschaltet haben. Gewöhnlicher Text: Wenn Sie möchten, können Sie die Datei einfach löschen.</td></tr>" +
			"<tr><td>holdtotype-stats.json</td><td>Statistik: Zahlen pro Tag, ohne Text; löschen Sie die Datei, um neu anzufangen.</td></tr>" +
			"<tr><td>models</td><td>Der Ordner mit den heruntergeladenen Modellen, der schwerste Teil mit mehreren Gigabyte: Erkennungsmodelle, Editor-Modelle, das Übersetzungsmodell der Untertitel und in models/fast die Sprachpakete des Übersetzers „Schnell“. Auch er lässt sich auf einen anderen Rechner mitnehmen, damit nichts neu geladen werden muss.</td></tr>" +
			"<tr><td>transcripts</td><td>Die Mitschriften der Untertitel, eine Textdatei pro Durchlauf, ihre Übersetzungen, wenn die Übersetzung eingeschaltet ist, und die Zusammenfassungen der Besprechungen, mit dem Wort summary im Namen. Es sind Ihre Dokumente: Die Deinstallation entfernt sie nur, wenn Sie auch das Löschen von Einstellungen und Daten verlangen.</td></tr>" +
			"<tr><td>whisper-server, sherpa-server, llama-server, fast-translator</td><td>Die kleinen Programme, die die Modelle ausführen: whisper-server und sherpa-server mit sherpa-online-server für die Erkennung, llama-server für das Editor-Modell, llama-server-gpu für das Übersetzungsmodell auf der Grafikkarte, fast-translator für den Übersetzer „Schnell“. Ohne sie ist ein Modell nur eine Datei, die niemand lesen kann.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-privacy\">Was ins Internet geht und was nicht</p>" +
			"<ul>" +
			"<li><b>Die Stimme</b> wird weder gespeichert noch gesendet, es sei denn, Sie haben selbst die Erkennung auf einem anderen Rechner eingeschaltet.</li>" +
			"<li><b>Untertitel</b> werden hier erkannt, genau wie Diktate, und die Mitschrift bleibt im Ordner transcripts; bei Erkennung auf einem anderen Rechner gehen die Sätze an diesen Server; bei Übersetzung durch den externen Server geht jeder fertige Satzteil an ihn.</li>" +
			"<li><b>Der Text</b> verlässt den Rechner nicht, es sei denn, Sie haben selbst einen externen Server für die Nachbearbeitung eingeschaltet.</li>" +
			"<li><b>Der Verlauf</b> liegt als Datei neben der App und wird nach der von Ihnen gesetzten Frist geleert.</li>" +
			"<li><b>Das Netz</b> wird gebraucht, um ein Modell, das Übersetzungsmodell oder ein Sprachpaket herunterzuladen, auf Hugging Face nach Modellen zu suchen und nach Updates zu sehen. Die Prüfung lässt sich abschalten.</li>" +
			"<li><b>Der Schlüssel</b> für einen externen Dienst wird mit Mitteln von Windows verschlüsselt gespeichert und landet nie im Protokoll.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-trouble\">Wenn etwas schiefgeht</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Der Text erscheint nicht im Feld</td><td>Das Programm nimmt kein Einfügen aus der Zwischenablage an. Schalten Sie „Zeichenweise Eingabe (für Felder ohne Einfügen)“ auf der Registerkarte „Steuerung & Verhalten“ ein oder fügen Sie eine kleine Verzögerung vor dem Einfügen hinzu.</td></tr>" +
			"<tr><td>Das Diktat startet nicht</td><td>Das Tastenkürzel ist von einem anderen Programm belegt. Legen Sie ein anderes fest, am besten mit der Windows-Taste, solche sind seltener belegt.</td></tr>" +
			"<tr><td>Aufgenommen wurde nur Stille</td><td>Falsches Mikrofon, oder es ist stummgeschaltet. Öffnen Sie die Registerkarte „Mikrofon“, schauen Sie auf den Pegelbalken und drücken Sie „Mikrofon prüfen“.</td></tr>" +
			"<tr><td>Das erste Diktat kam später als sonst</td><td>Das Modell wird beim ersten Gebrauch nach dem Start in den Speicher geladen, und wieder nach einem Entladen: mit der Schaltfläche „Entladen“, mit dem Symbol in der Zeile des Modells oder durch die Einstellung „Modelle bei Leerlauf entladen“. Die Aufnahme beginnt trotzdem sofort, und der Text erscheint, sobald das Modell geladen ist. Stört die Verzögerung, stellen Sie „Modelle bei Leerlauf entladen“ auf der Registerkarte „Modelle“ auf „nicht entladen“.</td></tr>" +
			"<tr><td>Das Modell ist nicht installiert</td><td>„Status“ und die Zeile unten im Fenster sagen, für welche Sprache das Modell fehlt. Laden Sie es auf der Registerkarte „Modelle“ herunter oder wählen Sie auf der Registerkarte „Sprachen“ ein anderes installiertes Modell für diese Sprache.</td></tr>" +
			"<tr><td>Die Untertitel werden nicht übersetzt</td><td>Unter der Überschrift „Übersetzung“ auf der Registerkarte „Untertitel & Übersetzung“ sagt eine Zeile, warum: Das Übersetzungsmodell oder ein Sprachpaket ist nicht heruntergeladen oder lädt noch, der externe Server ist nicht eingerichtet, oder die Übersetzungssprache ist die Sprache der Rede selbst. Laden Sie das Fehlende, richten Sie den Server ein oder wählen Sie einen anderen Übersetzer; das Programm wechselt ihn nie von selbst. Denken Sie daran, dass „Externer Server“ jeden erkannten Satz an seine Adresse schickt.</td></tr>" +
			"<tr><td>Die Meldung „Erkennung nicht verfügbar“</td><td>Die Erkennung auf einem anderen Rechner ist gewählt, aber keine Adresse gesetzt. Tragen Sie die Adresse ein oder kehren Sie zu „Auf diesem Rechner“ zurück.</td></tr>" +
			"<tr><td>Die Nachbearbeitung ändert nichts</td><td>Kein Prompt ist angehakt, kein Modell gewählt, oder der externe Server antwortet nicht. Der Grund steht auf der Registerkarte selbst, neben dem Schalter.</td></tr>" +
			"<tr><td>Der Text ist seltsam, Wörter sind ersetzt</td><td>Schauen Sie in „Regeln“: Wahrscheinlich hat eine Ersetzung oder ein Sprachbefehl gegriffen.</td></tr>" +
			"<tr><td>Nichts davon trifft zu</td><td>„System“ → „Protokoll öffnen“. Die App schreibt dort alles über sich auf, und der Grund steht meist in Worten da.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\" style=\"margin-top:16px\">Keine Antwort gefunden? Schreiben Sie eine E-Mail über die Registerkarte „Kontakte“ oder eröffnen Sie ein Issue im Repository. Beides liest der Autor.</p>",
		"S_WIZ_HELLO":      "Zwei Minuten Einrichtung",
		"S_WIZ_HELLO_TEXT": "{app} macht aus Ihrer Stimme Text direkt an der Eingabemarke: Tastenkürzel halten, Satz sprechen, loslassen — der Text steht da. Alles läuft auf Ihrem Rechner, der Ton verlässt ihn nie.",
		"S_WIZ_LATER":      "Alles, was wir jetzt wählen, lässt sich später in den Einstellungen ändern.",
		"S_WIZ_MODEL_TEXT": "Das Modell für Ihre Sprache wird für Sie ausgewählt und im Hintergrund geladen.",
		"S_WIZ_PICKED":     "Ausgewählt für: %s",
		"S_WIZ_DL_BG":      "Wird im Hintergrund geladen, Sie können weitermachen",
		"S_WIZ_DL_FAIL":    "Das Laden wurde unterbrochen: %s",
		"S_WIZ_RETRY":      "Erneut versuchen",
		"S_WIZ_TRY_DL":     "Das Modell wird noch geladen (%d%%). Das Feld funktioniert, sobald es bereit ist.",
		"S_WIZ_TRY_LOAD":   "Das Modell wird geladen…",
		"S_WIZ_TRY_LIVE":   "Mit %s erscheinen die Wörter in der Leiste, während Sie noch sprechen.",
		"S_WIZ_DONE_DL":    "Das Modell wird noch geladen. Das Diktieren funktioniert von selbst, sobald es da ist.",
		"S_WIZ_INPUT_TEXT": "Diese Tastenkombination halten Sie beim Sprechen. Sagen Sie etwas und prüfen Sie, ob sich der Pegelbalken bewegt.",
		"S_WIZ_T_TRY":      "Ausprobieren",
		"S_WIZ_TRY_PH":     "hier erscheint der Text",
		"S_WIZ_T_DONE":     "Fertig",
		"S_WIZ_DONE_TEXT":  "{app} wohnt im Infobereich: Linksklick auf das Symbol öffnet die Einstellungen, Rechtsklick das Menü. Diktieren können Sie in jedem Fenster mit Eingabemarke.",
		"S_AUTORUN":        "Mit Windows starten",
		"S_AUTORUN_SUB":    "Ein Eintrag im Autostart des aktuellen Benutzers",
		"S_WIZ_SKIP":       "Überspringen",
		"S_WIZ_BACK":       "Zurück",
		"S_WIZ_NEXT":       "Weiter",
		"S_WIZ_FINISH":     "Fertigstellen",
		"S_WIZ_WAIT":       "Warte auf den ersten Satz…",
		"S_WIZ_HEARD":      "Gehört:",
		"S_WIZ_HAVE":       "Alles Nötige ist schon geladen",
		"S_WIZ_TRY_TEXT":   "Setzen Sie die Eingabemarke ins Feld unten, halten Sie %s, sprechen Sie einen Satz und lassen Sie los.",
	}
	settingsStrings["fr"] = map[string]string{
		"S_SUBS_ON": "Les sous-titres tournent",
		"S_SUBS_HERO_HINT": "démarrez-les — un appel ou une vidéo devient du texte à l'écran",
		"S_SUBS_HERO_START": "Démarrer manuellement",
		"S_SUBS_HERO_STOP": "Arrêter",
		"S_UPDATED_TO": "Mis à jour vers la version %s",
		"S_SUBS_HERO_LIVE": "%s · les mots au fil de la parole",
		"S_SUBS_HERO_PHRASES": "%s · le texte après chaque phrase",
		"S_NAV_SUBS": "Sous-titres, traduction",
		"S_SUBS_HINT": "L'application note ce que joue l'ordinateur – un appel, une vidéo – et affiche les mots dans une fenêtre au-dessus des autres.",
		"S_SUBS_NOTICE": "Vos interlocuteurs doivent savoir que leurs paroles sont transcrites.",
		"S_SUBS_START": "Démarrer les sous-titres",
		"S_SUBS_STOP": "Arrêter les sous-titres",
		"S_SUBS_OFF": "Les sous-titres sont arrêtés",
		"S_SUBS_LOADING": "Chargement de %s…",
		"S_SUBS_LISTEN_LIVE": "À l'écoute du son de l'ordinateur · %s, les mots au fil de la parole",
		"S_SUBS_LISTEN_PHRASES": "À l'écoute du son de l'ordinateur · %s, le texte après chaque phrase",
		"S_SUBS_RESTARTING": "La reconnaissance redémarre…",
		"S_SUBS_LANG": "Langue parlée",
		"S_SUBS_LANG_SUB": "La langue de ce que vous écoutez, distincte de la langue de dictée",
		"S_SUBS_M_LIVE": "%s écrira : les mots apparaissent au fil de la parole.",
		"S_SUBS_M_PHRASES": "%s écrira : le texte apparaît une fois chaque phrase terminée.",
		"S_SUBS_M_ABSENT": "%s est choisi pour cette langue mais n'est pas installé.",
		"S_SUBS_M_WHISPER": "%s est un modèle Whisper : sur un processeur il lui faut de nombreuses secondes par phrase, le texte aura donc un net retard sur la parole. Un modèle en streaming ou un modèle rapide convient mieux aux sous-titres.",
		"S_SUBS_GO_MODELS": "Ouvrir « Langues »",
		"S_SUBS_REMOTE": "La reconnaissance tourne sur un autre ordinateur : chaque phrase est envoyée à ce serveur.",
		"S_SUBS_TR": "Traduction",
		"S_SUBS_TR_ONLY_SUB": "ce qui est entendu est masqué, la fenêtre ne se partage pas",
		"S_SUBS_FPK_ABSENT": "Non téléchargé",
		"S_SUBS_TR_LANG": "Langue de traduction",
		"S_SUBS_SENT": "Traduire des phrases entières",
		"S_SUBS_SENT_SUB": "un modèle repère la fin de la phrase d'après le sens, et elle est traduite en entier ; la traduction arrive un peu plus tard",
		"S_SUBS_SENT_NONE": "Aucun modèle pour cela pour l'instant.",
		"S_PUNCT_FOR": "pour les sous-titres : trouve la fin de la phrase",
		"S_PUNCT_USED": "sert aux sous-titres : trouve la fin de la phrase",
		"S_PUNCT_TIP": "un modèle de ponctuation sur le processeur : repère d'après le sens où finit la phrase, en 89 langues",
		"S_PUNCT_DEL_USED": "Le modèle « %s » %s. Le supprimer ? Les sous-titres seront de nouveau traduits selon les pauses de la parole.",
		"S_SUBS_TR_MISS_MODEL_GET": "« Haute qualité » est choisi, mais le modèle de traduction est encore en téléchargement, le texte s'affiche donc pour l'instant tel qu'il a été entendu.",
		"S_SUBS_TR_MISS_PACK_GET": "« Rapide » est choisi, mais le pack de langue %s est encore en téléchargement, le texte s'affiche donc pour l'instant tel qu'il a été entendu.",
		"S_SUBS_TR_MISS_PACKS": "« Rapide » est choisi, mais il n'y a aucun pack de langue pour cette langue de traduction, le texte s'affiche donc tel qu'il a été entendu.",
		"S_SUBS_TR_MISS_PACKS_GET": "« Rapide » est choisi, mais le pack de langue est encore en téléchargement, le texte s'affiche donc pour l'instant tel qu'il a été entendu.",
		"S_SUBS_Q_HINT": "un modèle sur la carte graphique : la traduction arrive phrase par phrase, un instant après la parole",
		"S_SUBS_F_HINT": "un moteur léger qui fonctionne sans carte graphique : il traduit une phrase en quelques centièmes de seconde, plus littéralement que le modèle",
		"S_SUBS_F_USED": "occupé",
		"S_SUBS_F_NONE": "aucun",
		"S_SUBS_F_GETTING": "téléchargement… %s %",
		"S_SUBS_F_AUTO": "La langue parlée est reconnue aux premiers mots ; la parole qui a un pack est traduite.",
		"S_SUBS_F_TWO": "%s se traduit en deux étapes : d'abord en anglais, puis en %s.",
		"S_SUBS_F_TO_DE": "allemand",
		"S_SUBS_F_TO_ES": "espagnol",
		"S_SUBS_F_TO_FR": "français",
		"S_SUBS_F_TO_IT": "italien",
		"S_SUBS_F_TO_PL": "polonais",
		"S_SUBS_F_TO_UK": "ukrainien",
		"S_SUBS_F_TO_RU": "russe",
		"S_SUBS_F_ADD": "Ajouter un pack",
		"S_SUBS_ADD_TITLE": "Ajouter un pack de langue",
		"S_SUBS_ADD_HAVE": "déjà téléchargé",
		"S_SUBS_ADD_HINT": "Le moteur léger n'a de packs que depuis et vers l'anglais. Les autres paires se traduisent en deux étapes — d'abord vers l'anglais, puis à partir de lui — et demandent les deux packs.",
		"S_SUBS_PACK_DLG": "Téléchargement du pack de langue",
		"S_SUBS_PACK_ASK": "Le pack de langue « %s » n'est pas téléchargé (%s). Commencer le téléchargement ?",
		"S_SUBS_API_HINT": "Un serveur externe traduit les sous-titres : OpenAI, Groq, votre vLLM — tout ce qui a une API compatible. C'est le même serveur que pour le post-traitement : le modifier ici le modifie aussi là-bas.",
		"S_SUBS_API_NONE": "non configuré",
		"S_SUBS_API_WARN": "⚠ Le texte reconnu des sous-titres partira vers cette adresse. Le son ne part jamais. La clé est stockée chiffrée.",
		"S_SUBS_API_CLEAR_MORE": "Les sous-titres restent sans traduction jusqu'à ce que vous choisissiez un autre traducteur.",
		"S_SUBS_ROWS_SUB": "avec la traduction — dans chaque partie de la fenêtre",
		"S_SUBS_ROWS_SUB_COLS": "avec la traduction sur deux colonnes — deux fois plus : les lignes y sont deux fois plus courtes",
		"S_SUBS_LAYOUT": "Disposition",
		"S_SUBS_LAYOUT_ROWS": "sur deux lignes",
		"S_SUBS_LAYOUT_COLS": "sur deux colonnes",
		"S_SUBS_LAYOUT_ONLY": "traduction seule",
		"S_SUBS_ROWS_SUB_ONLY": "la fenêtre ne se partage pas : autant de lignes dans toute la fenêtre",
		"S_SUBS_LAYOUT_TIP": "la limite entre les parties se déplace à la souris",
		"S_SUBS_TR_SAME": "La langue de traduction est la même que la langue parlée : il n'y a rien à traduire.",
		"S_SUBS_WHO_QUALITY": "Haute qualité",
		"S_SUBS_WHO_TITLE": "Traducteur",
		"S_LISTEN_TITLE": "Ce que les sous-titres écoutent",
		"S_LISTEN_LEAD": "Les sous-titres écoutent tout le son de l'ordinateur ou seulement les programmes choisis — par exemple uniquement l'appel, sans musique ni notifications.",
		"S_LISTEN_ALL": "Tout le son de l'ordinateur",
		"S_LISTEN_ALL_HINT": "tout ce que joue l'ordinateur : appels, vidéos, musique, notifications",
		"S_LISTEN_APPS": "Programmes choisis",
		"S_LISTEN_APPS_HINT": "seulement ce que jouent les programmes que vous activez ci-dessous",
		"S_LISTEN_HEAD": "Programmes avec du son",
		"S_LISTEN_REFRESH": "Actualiser",
		"S_LISTEN_PLAY": "joue du son",
		"S_LISTEN_QUIET": "silencieux",
		"S_LISTEN_GONE": "pas lancé",
		"S_LISTEN_WHOLE": "Le programme est choisi en entier : les onglets du navigateur ne peuvent pas être séparés.",
		"S_LISTEN_EMPTY": "Aucun programme ne joue de son pour le moment. Lancez le son dans le programme voulu et appuyez sur « Actualiser ».",
		"S_LISTEN_WAIT": "Les sous-titres commenceront à écouter dès qu'un des programmes choisis jouera du son.",
		"S_LISTEN_NONE": "Activez au moins un programme, sinon les sous-titres n'ont rien à écouter.",
		"S_LISTEN_CANT": "Sur cet ordinateur, Windows ne fournit pas le son d'un seul programme. Les sous-titres écoutent tout le son.",
		"S_LISTEN_MIC": "Entendre aussi mon micro",
		"S_LISTEN_MIC_SUB": "votre voix ira aussi dans les sous-titres et la traduction ; utilisez un casque, sinon le micro entendra vos interlocuteurs une seconde fois",
		"S_LISTEN_ON": "écoutent %s",
		"S_LISTEN_ON_ALL": "écoutent tout le son de l'ordinateur et le micro",
		"S_LISTEN_OFF": "démarrez-les — la parole de %s devient du texte à l'écran",
		"S_LISTEN_OFF_ALL": "démarrez-les — le son de l'ordinateur et le micro deviennent du texte à l'écran",
		"S_LISTEN_OFF_NONE": "activez des programmes dans l'onglet « %s » — les sous-titres n'écouteront qu'eux",
		"S_LISTEN_WAIT1": "attendent %s : le programme ne joue pas encore de son",
		"S_LISTEN_WAITN": "attendent %s : aucun ne joue encore de son",
		"S_LISTEN_WAIT0": "attendent : activez au moins un programme dans l'onglet « %s »",
		"S_LISTEN_STATE1": "Les sous-titres attendent %s : le programme ne joue pas encore de son",
		"S_LISTEN_STATEN": "Les sous-titres attendent %s : aucun ne joue encore de son",
		"S_LISTEN_STATE0": "Les sous-titres attendent : activez au moins un programme ci-dessous",
		"S_LISTEN_AND": " et ",
		"S_LISTEN_SEP": ", ",
		"S_LISTEN_MORE_ON": "one:%d autre programme|other:%d autres programmes",
		"S_LISTEN_MORE_OFF": "one:%d autre programme|other:%d autres programmes",
		"S_LISTEN_MORE_WAIT": "one:%d autre programme|other:%d autres programmes",
		"S_LISTEN_MIC_ON": "le micro",
		"S_LISTEN_MIC_OFF": "du micro",
		"S_LISTEN_MICQ1": "écoutent le micro ; %s ne joue pas encore de son",
		"S_LISTEN_MICQN": "écoutent le micro ; les programmes choisis ne jouent pas encore de son",
		"S_LISTEN_MICQ0": "écoutent le micro ; aucun programme choisi",
		"S_SUBS_WHO_SERVER": "Serveur externe",
		"S_SUBS_TRM_CHECKING": "Vérification du fichier…",
		"S_SUBS_TRM_READY": "Prêt",
		"S_SUBS_TRM_RUNNING": "Prêt, chargé sur la carte graphique",
		"S_SUBS_TRM_BAD": "Le fichier du dossier models est endommagé ou incomplet",
		"S_SUBS_TRM_ERR": "Non téléchargé : %s",
		"S_SUBS_TRM_SMALL": "Cet ordinateur ne peut pas le faire tourner : il faut une carte graphique d’au moins %s Go de mémoire propre, la vôtre a %s Go.",
		"S_SUBS_TRM_INTEGRATED": "Cet ordinateur ne peut pas le faire tourner : il n'a qu'une puce graphique intégrée, qui partage la mémoire de l'ordinateur.",
		"S_SUBS_TRM_NOCARD": "Cet ordinateur ne peut pas le faire tourner : Windows ne signale aucune carte graphique.",
		"S_SUBS_TRM_UNKNOWN": "Cet ordinateur ne peut pas le faire tourner : cette version de Windows ne décrit pas sa carte graphique.",
		"S_SUBS_TRM_DOWN": "N'a pas démarré : %s",
		"S_SUBS_TRM_DEL_SURE": "Supprimer ?",
		"S_SUBS_TRM_W_VULKAN": "le pilote graphique n'offre pas Vulkan",
		"S_SUBS_TRM_W_DEVICE": "le moteur ne voit pas cette carte graphique",
		"S_SUBS_TRM_W_MEMORY": "pas assez de mémoire libre sur la carte graphique",
		"S_SUBS_TRM_W_CRASH": "le moteur s'est arrêté pendant le chargement",
		"S_SUBS_TRM_W_TIMEOUT": "le moteur n'a pas répondu à temps",
		"S_SUBS_TRM_W_PORT": "son port est pris par un autre programme",
		"S_SUBS_TRM_W_EXE": "llama-server-gpu.exe manque à côté du programme",
		"S_NAV_MEET": "Résumés",
		"S_MEET_HINT": "des conversations de plus d'une minute que les sous-titres ont enregistrées dans un fichier",
		"S_MEET_FIND": "Trouver un résumé…",
		"S_MEET_EMPTY": "Ici apparaîtront les conversations que les sous-titres enregistrent dans un fichier.",
		"S_MEET_SUM": "Résumé",
		"S_MEET_AUTO": "Rédiger le résumé juste après la réunion",
		"S_MEET_AUTO_SUB": "quand vous arrêtez les sous-titres, si la conversation a duré plus de cinq minutes",
		"S_MEET_LANG": "Langue du résumé",
		"S_MEET_WHO": "Le résumé est rédigé par %s, le modèle qui traduit aussi les sous-titres. La conversation reste sur cet ordinateur.",
		"S_MEET_WHO_ONLY": "Le résumé est rédigé par %s. La conversation reste sur cet ordinateur.",
		"S_MEET_WHO_SERVER": "Le résumé est rédigé par votre serveur, celui qui traduit les sous-titres. Le texte de la conversation lui est envoyé.",
		"S_MEET_NEED": "Le résumé a besoin du modèle %s, %s.",
		"S_MEET_GETTING": "Téléchargement de %s · %s",
		"S_MEET_NOCARD": "Le résumé a besoin d'une carte graphique avec 4 Go de mémoire, et cet ordinateur n'en a pas.",
		"S_MEET_NOSAVE": "La transcription n'est pas enregistrée, aucune nouvelle réunion n'apparaîtra ici.",
		"S_MEET_SAVE_ON": "Activer l'enregistrement",
		"S_MEET_MAKE": "Rédiger le résumé",
		"S_MEET_RETRY": "Réessayer",
		"S_MEET_REDO": "Rédiger à nouveau",
		"S_MEET_DEL": "Supprimer la réunion",
		"S_MEET_BACK": "Tous les résumés",
		"S_MEET_STOP": "Arrêter",
		"S_MEET_FILE": "Ouvrir le fichier de transcription",
		"S_MEET_PLACE": "Montrer ce passage de la conversation",
		"S_MEET_ST_QUEUE": "attend son tour…",
		"S_MEET_ST_SUBS": "attend la fin des sous-titres…",
		"S_MEET_ST_MODEL": "attend le modèle…",
		"S_MEET_ST_LOAD": "charge le modèle…",
		"S_MEET_ST_READ": "lit la conversation…",
		"S_MEET_ST_WRITE": "rédige le résumé…",
		"S_MEET_ST_READ_N": "lit la conversation, partie %s sur %s…",
		"S_MEET_ST_WRITE_N": "rédige le résumé, partie %s sur %s…",
		"S_MEET_BRIEF": "En bref",
		"S_MEET_DECIDED": "Décidé",
		"S_MEET_TODO": "À faire",
		"S_MEET_OPEN": "Questions ouvertes",
		"S_MEET_TOPICS": "Ce dont on a parlé",
		"S_MEET_N_DECIDED": "décidé %s",
		"S_MEET_N_TODO": "à faire %s",
		"S_MEET_N_OPEN": "questions %s",
		"S_MEET_TALK": "Conversation",
		"S_MEET_TR": "traduction",
		"S_MEET_ORIG": "original",
		"S_MEET_NONE": "Pas encore de résumé",
		"S_MEET_DEL_ASK": "Supprimer la réunion « %s » ? La transcription et tout ce qui s'y rapporte iront dans la Corbeille de Windows.",
		"S_MEET_DEL_GONE": "Supprimer la réunion « %s » ? La transcription et tout ce qui s'y rapporte seront supprimés définitivement : ce lecteur n'a pas de Corbeille.",
		"S_MEET_DEL_TITLE": "Suppression d'une réunion",
		"S_MEET_BUSY": "Cette réunion ne peut pas être supprimée maintenant : son résumé est encore en cours de rédaction.",
		"S_MEET_ERR": "Le résumé n'a pas abouti : %s.",
		"S_MEET_W_EMPTY": "le modèle a renvoyé une réponse vide",
		"S_MEET_W_FILE": "le fichier n'a pas été écrit",
		"S_MEET_W_WINDOW": "le contexte du modèle sur votre serveur est trop petit pour cette conversation",
		"S_MEET_W_NOSERVER": "le serveur n'a pas répondu",
		"S_MEET_W_SERVER": "le serveur a répondu par une erreur (%s)",
		"S_SUBS_TRM_DL": "Télécharger",
		"S_SUBS_TRM_CANCEL": "Annuler",
		"S_SUBS_TRM_DEL": "Supprimer",
		"S_SUBS_TRM_TERMS": "Conditions d'utilisation du modèle",
		"S_SUBS_Q_AUTO": "Le traducteur trouve lui-même le sujet de la conversation et ses termes, d'après ce qui a déjà été dit.",
		"S_TRM_F_G4": "plus précis avec les termes",
		"S_TRM_F_G3": "le modèle précédent",
		"S_TRM_F_TG": "le texte le plus fluide ; ne tient pas compte du sujet de la conversation",
		"S_TRM_F_EU": "langues européennes ; il faut une carte graphique de 8 Go ou plus",
		"S_TRM_OWN_TIP": "le fichier %s du dossier models",
		"S_TRM_OWN_WARN": "non vérifié : la traduction risque de ne pas marcher",
		"S_TRM_NOFIT": "ne tient pas : il faut une carte graphique d’au moins %s Go, la vôtre a %s Go",
		"S_TRM_VRAM": "mémoire de la carte graphique : %s Go",
		"S_TRM_NOTOPIC": "ne tient pas compte du sujet de la conversation",
		"S_TRM_DISK": "%s sur le disque",
		"S_TRM_NONE": "Aucun modèle de traduction pour l'instant.",
		"S_TRM_GET": "Télécharger %s · %s",
		"S_TRM_LIB_TIP": "un modèle de traduction sur la carte graphique : %s",
		"S_TRM_LIB_FOR": "pour traduire les sous-titres : %s",
		"S_TRM_REC": "recommandé",
		"S_TRM_FITS": "tient dans la carte graphique",
		"S_SUBS_TR_MISS_CARD": "« Haute qualité » est choisi, mais la carte graphique de cet ordinateur ne convient pas, le texte s'affiche donc tel qu'il a été entendu.",
		"S_SUBS_TR_MISS_MODEL": "« Haute qualité » est choisi, mais le modèle de traduction n'est pas téléchargé, le texte s'affiche donc tel qu'il a été entendu.",
		"S_SUBS_TR_MISS_START": "« Haute qualité » est choisi, mais le modèle de traduction n'a pas démarré sur la carte graphique, le texte s'affiche donc tel qu'il a été entendu jusqu'au prochain démarrage des sous-titres.",
		"S_SUBS_TR_MISS_SERVER": "« Serveur externe » est choisi, mais il n'est pas configuré, le texte s'affiche donc tel qu'il a été entendu.",
		"S_SUBS_WHO_FAST": "Rapide",
		"S_SUBS_FPK": "packs de langue",
		"S_SUBS_FPK_CHECKING": "Vérification des fichiers…",
		"S_SUBS_FPK_BAD": "Un fichier du pack est endommagé ou incomplet",
		"S_SUBS_FPK_ERR": "Non téléchargé : %s",
		"S_SUBS_FPK_EXE": "fast-translator.exe manque à côté du programme",
		"S_SUBS_TR_MISS_PACK": "« Rapide » est choisi, mais le pack de langue %s n'est pas téléchargé, le texte s'affiche donc tel qu'il a été entendu.",
		"S_SUBS_TR_MISS_LANG": "« Rapide » est choisi, mais la langue parlée n'a pas pu être reconnue d'après les mots, le texte s'affiche donc tel qu'il a été entendu jusqu'au prochain démarrage des sous-titres.",
		"S_SUBS_TR_MISS_FAST": "« Rapide » est choisi, mais le moteur de traduction léger n'a pas démarré, le texte s'affiche donc tel qu'il a été entendu jusqu'au prochain démarrage des sous-titres.",
		"S_SUBS_KEY": "Raccourci clavier",
		"S_SUBS_KEY_SUB": "Démarre et arrête les sous-titres depuis n'importe quelle fenêtre",
		"S_SUBS_SAVE": "Enregistrer la transcription",
		"S_SUBS_SAVE_SUB": "Un fichier texte par session dans le dossier transcripts à côté du programme, et un second avec la traduction quand la traduction est activée",
		"S_SUBS_FOLDER": "Dossier des transcriptions",
		"S_SUBS_WINDOW": "Fenêtre des sous-titres",
		"S_SUBS_ROWS": "Lignes de texte",
		"S_SUBS_SIZE": "Taille du texte",
		"S_SUBS_SIZE_S": "Petite",
		"S_SUBS_SIZE_M": "Moyenne",
		"S_SUBS_SIZE_L": "Grande",
		"S_SUBS_BOX": "Taille de la fenêtre",
		"S_SUBS_BOX_SUB": "tirez les bords et les coins de la fenêtre à la souris ; la taille est retenue pour chaque résolution d'écran, et « Lignes de texte » s'applique tant qu'il n'y en a pas",
		"S_SUBS_BOX_BTN": "Rétablir la taille",
		"S_SUBS_BOX_DONE": "La fenêtre revient à sa taille par défaut",
		"S_SUBS_FREE": "Place à vous",
		"S_SUBS_FREE_SUB": "la fenêtre se déplace où vous voulez, l'emplacement est retenu pour chaque résolution d'écran",
		"S_SUBS_POS": "Où afficher la fenêtre",
		"S_SUBS_POS_SCHEME_SUB": "cliquez sur l’écran — la fenêtre s’y place",
		"S_SUBS_POS_DRAG_SUB": "faites glisser la marque ou la fenêtre elle-même — elle va où vous voulez",
		"S_SUBS_MON": "Écran",
		"S_SUBS_MON_SUB": "sur quel moniteur afficher la fenêtre des sous-titres",
		"S_TITLE": "{app} — Réglages", "S_DICT_HINT": "Termes, noms et abréviations séparés par des virgules — un indice pour l'oreille, pas des commandes. Cela vaut pour Whisper ; le russe via GigaAM l'ignore. Le jeu par défaut suit la langue de reconnaissance jusqu'à ce que vous écriviez le vôtre.",
		"S_TR_DEFAULT": "Changer la langue de sortie du texte", "S_TR_TARGET": "Langue de sortie du texte par défaut", "S_TR_ASK": "Demander la langue de sortie du texte", "S_TR_ASK_NEVER": "Ne pas demander — traduire aussitôt",
		"S_SRCLANG_SUB": "vous la parlez ; elle détermine le modèle de reconnaissance",
		"S_TR_LANGS_SUB": "ces langues deviennent des boutons sur le bandeau à l’insertion",
		"S_TR_UNAVAIL": "%s ne sait pas traduire — le texte restera dans la langue source",
		"S_TR_GET_WHISPER": "Télécharger %s pour la traduction (%d Mo)",
		"S_TR_STANDIN": "%s ne sait pas traduire — le bandeau proposera %s à la place",
		"S_TR_LOCK": "%s ne peut pas être retirée de la liste — c’est la langue de sortie du texte par défaut. Choisissez une autre langue par défaut, et %s pourra être exclue.",
		"S_TR_LOCK_OK": "Compris",
		"S_TR_ONE": "Plusieurs langues sont cochées, mais sans question la traduction ira toujours vers une seule — %s (langue de sortie par défaut). Les autres restent cochées mais sont désactivées.",
		"S_TR_NOMODEL": "%s ne sait pas traduire. Si vous continuez, la traduction sera désactivée et indisponible tant que ce modèle travaille.",
		"S_TR_CONFIRM": "Confirmer",
		"S_TR_ASK_ALWAYS": "Demander à chaque fois", "S_TR_ASK_TIMEOUT": "Demander, avec délai", "S_TR_SECONDS": "Délai, s",
		"S_TR_LANGS": "Langues du dialogue",
		"S_LLM_HINT": "Les profils cochés s'appliquent l'un après l'autre, de haut en bas, lors d'une dictée normale. Rien de coché — le texte est inséré tel quel.",
		"S_PROF_ADD": "Ajouter", "S_PROF_NAME": "Nom", "S_PROF_PROMPT": "Prompt", "S_PROF_TEST": "Test",
		"S_HOTKEY": "Raccourci clavier", "S_CHANGE": "Changer…", "S_UILANG": "Langue de l'interface", "S_AUTO": "Comme le système",
		"S_SEC_SOUND": "Son", "S_BEEP": "Signaux sonores", "S_SOUND": "Son du signal",
		"S_SND_SPEECH": "Voix de Windows", "S_SND_CHIME": "Clochette", "S_SND_SOFT": "Doux", "S_SND_MARIMBA": "Marimba",
		"S_SND_BLIP": "Blip", "S_SND_POP": "Pop",
		"S_AUTOENTER": "Appuyer Entrée après insertion (envoi auto)", "S_RESTORE": "Restaurer le presse-papiers après insertion",
		"S_NAV_HISTORY": "Historique", "S_HIST_ON": "Conserver l'historique des dictées", "S_HIST_ON_SUB": "texte seul, sur cet ordinateur ; l'audio n'est jamais conservé",
		"S_HIST_DAYS": "Combien de jours conserver", "S_HIST_MAX": "Combien d'entrées conserver",
		"S_HIST_SKIP": "Ne jamais enregistrer depuis ces programmes", "S_HIST_SKIP_SUB": "séparés par des virgules : keepass.exe, 1password.exe", "S_SKIP_ADD_DLG": "Ajout d'un programme", "S_SKIP_EDIT_DLG": "Modification du programme", "S_SKIP_NAME": "Nom du programme", "S_SKIP_NAME_SUB": "Le nom de fichier sans chemin : keepass.exe. Une étoile finale attrape toutes les versions : 1password*", "S_SKIP_OPEN": "Programmes ouverts en ce moment", "S_SKIP_REFRESH": "Actualiser la liste", "S_SKIP_PICKED": "%d sur %d choisis", "S_SKIP_NONE": "Rien de choisi", "S_SKIP_EMPTY": "La liste est vide — l'historique est tenu pour tous les programmes", "S_SKIP_ADD_BTN": "Ajouter un programme", "S_SKIP_HINT": "Ce que vous dictez dans ces programmes n'arrive jamais dans l'historique. Le collage lui-même fonctionne normalement.",
		"S_HIST_LIST": "Entrées", "S_HIST_CLEAR": "Vider", "S_HIST_TILL": "jusqu'au %s", "S_HIST_TILL1": "jusqu'à demain", "S_HIST_TILL_FULL": "Sera supprimé le %s — conservation %s", "S_HIST_LIST_HINT": "Ce qui a été dicté : copier, coller dans n'importe quelle fenêtre ou supprimer.", "S_HIST_COPY": "Copier",
		"S_HIST_KEEP": "Durée de conservation",
		"S_UNIT_MIN": "minutes",
		"S_UNIT_HOUR": "heures",
		"S_UNIT_DAY": "jours",
		"S_HIST_FIND": "Chercher dans l'historique…", "S_HIST_EMPTY": "Pas encore d'historique", "S_HIST_ASK": "Supprimer tout l'historique des dictées ?",
		"S_SEC_CMD": "Commandes vocales", "S_CMD_HINT": "Ce que vous dites devient un saut de ligne, un signe, une annulation, l'effacement de la dernière insertion ou une mise en forme de la phrase au lieu d'atterrir dans le texte. Reconnues en mots entiers, appliquées de haut en bas, après les remplacements ; les commandes de mise en forme agissent à la fin de la dictée.",
		"S_CMD_ADD": "Ajouter une commande", "S_CMD_PRESET": "Ajouter les habituelles", "S_CMD_PH": "la phrase que vous direz",
		"S_CMD_NEWLINE": "saut de ligne", "S_CMD_PARAGRAPH": "nouveau paragraphe", "S_CMD_TEXT": "insérer du texte", "S_CMD_CANCEL": "annuler la dictée",
		"S_CMD_TEXT_PH": "quoi insérer", "S_CMD_EMPTY": "Aucune commande pour l'instant", "S_CMD_DEL": "Supprimer la commande",
		"S_CMD_P_NEWLINE": "nouvelle ligne", "S_CMD_P_PARAGRAPH": "nouveau paragraphe", "S_CMD_P_CANCEL": "annuler",
		"S_CMD_UNDO": "effacer la dernière insertion", "S_CMD_HEADING": "mettre en titre", "S_CMD_LIST": "mettre en liste",
		"S_CMD_CAPITAL": "majuscule initiale", "S_CMD_QUOTES": "mettre entre guillemets", "S_CMD_NOSTOP": "retirer le point final",
		"S_CMD_HEADING_PH": "signe avant le titre, p. ex. #", "S_CMD_LIST_PH": "mots qui joignent le dernier élément, p. ex. et", "S_CMD_QUOTES_PH": "signes d'ouverture et de fermeture, p. ex. « »",
		"S_CMD_END_NOTE": "À dire à la fin de la dictée ; dite seule, elle met en forme la suivante.",
		"S_CMD_UNDO_NOTE": "À dire seule. Efface la dernière insertion si vous n'avez ni tapé ni cliqué depuis et que la fenêtre est la même ; le texte déjà présent n'est jamais touché.",
		"S_CMD_P_UNDO": "efface ça", "S_CMD_P_HEADING": "en titre", "S_CMD_P_LIST": "en liste", "S_CMD_P_CAPITAL": "avec majuscule",
		"S_CMD_P_QUOTES": "entre guillemets", "S_CMD_P_NOSTOP": "sans point", "S_CMD_P_AND": "et", "S_CMD_P_MARKS": "«  »",
		"S_SEC_REPLACE": "Remplacements après la reconnaissance", "S_REPLACE_HINT": "Ce qui a été mal entendu devient ce que vous vouliez dire — juste après la reconnaissance, avant les prompts. Appliqués de haut en bas.",
		"S_REPL_WHOLE_FULL": "Mots entiers uniquement", "S_REPL_CASE_FULL": "Respecter la casse", "S_CMD_ACTION": "Action",
		"S_FM_ADD": "Ajouter",
		"S_TIP_REPL_LANG": "La règle ne s’applique que lorsque vous dictez dans la langue choisie. « toutes les langues » — elle s’applique toujours.",
		"S_TIP_REPL_CASE": "Majuscules et minuscules comptent : « git » et « Git » sont des mots différents. Désactivé — la casse est ignorée.",
		"S_TIP_REPL_WHOLE": "Le remplacement ne s’applique que si le texte forme un mot à part. Désactivé — il agit aussi à l’intérieur d’autres mots.",
		"S_TIP_CMD_ACTION": "Ce qui se passe quand vous prononcez la phrase : saut de ligne, nouveau paragraphe, votre texte, annulation de la dictée, effacement de la dernière insertion ou mise en forme de la phrase — titre, liste, majuscule initiale, guillemets ou sans point final.",
		"S_LIST_FILTER_PH": "rechercher…",
		"S_REPL_DEL": "Supprimer le remplacement",
		"S_LIST_NOTHING": "Rien trouvé : « %s »",
		"S_FM_T_REPL_ADD": "Ajout d'un remplacement", "S_FM_T_REPL_EDIT": "Modification du remplacement",
		"S_FM_T_CMD_ADD": "Ajout d'une commande", "S_FM_T_CMD_EDIT": "Modification de la commande",
		"S_MT_DEL": "Suppression du modèle", "S_MT_DEL_PROMPT": "Suppression du prompt", "S_MT_DL": "Téléchargement du modèle",
		"S_MT_TR_OFF": "Désactivation de la traduction", "S_MT_TR_ONE": "Traduction sans demander", "S_MT_TR_LOCK": "Langue de sortie par défaut",
		"S_MT_REMOTE": "Serveur distant", "S_MT_POST": "Serveur externe", "S_MT_HIST": "Effacement de l'historique",
		"S_MT_RESET": "Réinitialisation des réglages", "S_MT_EXE": "Chemin du serveur",
		"S_DICT_ADD": "Ajouter un mot", "S_FM_T_DICT_ADD": "Ajout d'un mot", "S_DICT_EMPTY": "Pas encore de mots",
		"S_DICT_ADD_PH": "un mot, ou plusieurs séparés par des virgules",
		"S_DICT_NOMODEL": "Le modèle actuel %s ne prend pas en charge le dictionnaire — seuls les modèles Whisper le lisent.",
		"S_OV_FREE": "Place à vous", "S_OV_FREE_SUB": "le bandeau se déplace où vous voulez",
		"S_OVPOS_DRAG_SUB": "faites glisser le bandeau à la souris — il va où vous voulez",
		"S_OVMON_N": "Écran %d",
		"S_POST_ENABLE": "Activer le post-traitement",
		"S_API_SUM_URL": "adresse", "S_API_SUM_MODEL": "modèle", "S_API_SUM_KEY": "clé", "S_API_SUM_TIMEOUT": "attente",
		"S_API_SUM_STATE": "état", "S_API_NO_MODEL": "non indiqué",
		"S_API_NONE": "non configuré — le post-traitement reste local",
		"S_POSTAPI_SETUP": "Configurer", "S_API_EDIT": "Modifier", "S_API_KEY_DEL": "Supprimer la clé", "S_API_DLG": "Serveur externe",
		"S_LLM_BLOCK": "Modèles installés", "S_LLM_IN_MEM": "en mémoire", "S_LLM_EJECT": "Décharger de la mémoire", "S_LLM_FOUND": "%d trouvés", "S_LLM_NOSEARCH": "pas encore de recherche", "S_LLM_SEARCH_HINT": "Saisissez un nom de modèle et appuyez sur « Chercher »", "S_LLM_INSTALLED": "installés",
		"S_LLM_SUM_MODEL": "modèle", "S_LLM_SUM_SIZE": "taille", "S_LLM_SUM_COUNT": "installés", "S_LLM_SUM_RAM": "mémoire",
		"S_LLM_NOPICK": "non choisi", "S_NO_PROMPTS": "Pas encore de prompts", "S_PROF_DRAG": "faites glisser pour réordonner",
		"S_PROF_NAME_PH": "nom du prompt", "S_PROF_TEST_PH": "écrivez une phrase pour essayer",
		"S_PF_NEW": "Nouveau prompt", "S_PF_EDIT": "Modification du prompt",
		"S_POST_NO_MODEL": "activé, mais aucun modèle choisi", "S_POST_NO_API": "activé, mais le serveur n'est pas configuré", "S_POST_BAD": "le serveur n'a pas répondu : %s", "S_POST_NO_PROMPT": "activé, mais aucun prompt coché", "S_API_TEST": "Tester la connexion", "S_API_TEST_RUN": "Vérification…", "S_API_TEST_OK": "Le serveur a répondu", "S_API_CLEAR": "Effacer", "S_API_CLEAR_ASK": "Supprimer l'adresse, le modèle et la clé du serveur externe ? Le post-traitement revient au modèle local.", "S_RAM_AVAIL": "Mémoire disponible : %s Go sur %s Go", "S_RAM_OF": "%s Go sur %s Go",
		"S_REPL_ADD": "Ajouter un remplacement", "S_REPL_FROM_PH": "git hub", "S_REPL_TO_PH": "GitHub",
		"S_REPL_WHOLE": "mots entiers", "S_REPL_CASE": "casse", "S_REPL_EMPTY": "Aucun remplacement pour l'instant",
		"S_PASTE_DELAY": "Délai avant l'insertion", "S_PASTE_DELAY_SUB": "quand le programme n'est pas encore prêt",
		"S_OVPOS": "Où afficher le bandeau", "S_OVPOS_SUB": "au curseur — près de l'endroit où vous tapez ; si l'application ne le montre pas, près du pointeur",
		"S_OVPOS_CARET": "Au curseur",
		"S_OVTEXT": "Afficher le texte reconnu", "S_OVTEXT_SUB": "sur le bandeau après l'insertion, au lieu du nombre de caractères",
		"S_OVERLAY": "Afficher le bandeau", "S_OVERLAY_SUB": "pendant la dictée, l’écran montre que l’enregistrement est en cours", "S_TYPEMODE": "Saisie caractère par caractère",
		"S_RECLANG": "Langue de la parole", "S_RECAUTO": "Auto",
		"S_LANG_KEY": "Raccourci propre", "S_LANG_KEY_SET": "Attribuer…", "S_LANG_KEY_CLEAR": "Retirer le raccourci", "S_LANG_KEY_HINT": "Maintenez-le pour dicter dans cette langue avec son modèle. Le raccourci principal garde la langue de la parole choisie plus haut.",
		"S_DL": "Télécharger", "S_DEL": "Supprimer",
		"S_M_BASE": "rapide, PC modestes", "S_M_SMALL": "équilibré", "S_M_MED": "Whisper pour toutes les langues ; celui qui traduit", "S_M_TURBO": "précision max sur CPU", "S_M_GIGAAM": "plus précis en russe, ponctue de lui-même", "S_M_PARAKEET": "25 langues européennes, ponctue d'elle-même",
		"S_THREADS":  "Threads CPU", "S_MINMS": "Enreg. min, ms", "S_MAXSEC": "Enreg. max, s",
		"S_AUTOSTART": "Démarrer whisper-server automatiquement", "S_PORT": "Port", "S_SERVEREXE": "Chemin de whisper-server", "S_SERVEREXE_SUB": "rempli automatiquement ; à changer seulement si le serveur est ailleurs", "S_EXE_RESET": "Réinitialiser", "S_EXE_WARN": "L'application trouve whisper-server à côté d'elle. Avec un chemin écrit à la main, déplacer le dossier empêchera la reconnaissance de démarrer. Modifier ?", "S_RESET_ALL": "Réinitialiser les réglages", "S_RESET_ALL_SUB": "tout revient d'usine, sauf les modèles et l'historique", "S_RESET_ALL_BTN": "Réinitialiser", "S_RESET_ALL_ASK": "Remettre tous les réglages d'usine ? Les modèles, l'historique et les prompts restent en place.", "S_RELOAD_CFG": "Relire config.json", "S_RELOAD_CFG_SUB": "si vous avez modifié le fichier à la main", "S_RELOAD_CFG_BTN": "Relire", "S_UPD_FOUND": "La version %s est sortie", "S_THEME": "Couleur", "S_THEME_SUB": "la couleur de la fenêtre, du bandeau et de l'icône", "S_THEME_GREEN": "Vert", "S_THEME_AMBER": "Ambre", "S_THEME_BLUE": "Bleu", "S_THEME_PINK": "Rose", "S_THEME_EDITOR": "Éditeur", "S_THEME_NEON": "Néon", "S_WND_MAX": "Occuper l'écran", "S_WND_RESTORE": "Taille précédente", "S_WND_MIN": "Réduire dans la zone de notification", "S_WND_CLOSE": "Fermer la fenêtre", "S_SKIN": "Design", "S_SKIN_SUB": "police, formes, effets et animations", "S_SKIN_TERMINAL": "Terminal", "S_SKIN_SOFT": "Doux", "S_SKIN_PAPER": "Document", "S_SKIN_FLUENT": "Fluent", "S_SKIN_STUDIO": "Studio",
		"S_SERVERURL": "Serveur externe (URL)", "S_URLHINT": "Si défini, le serveur local ne démarre pas",
		"S_STT_SRV": "Serveur de reconnaissance",
		"S_STT_SRV_HINT": "Les modèles Whisper tournent dans un programme séparé. Il peut fonctionner sur cet ordinateur ou sur un autre — choisissez lequel utiliser.",
		"S_SRV_LOCAL": "Sur cet ordinateur",
		"S_SRV_REMOTE": "Sur un autre ordinateur",
		"S_SRV_REMOTE_HINT": "Le même whisper-server, lancé ailleurs : serveur domestique, machine avec carte graphique, ordinateur voisin.",
		"S_SRV_K_AUTO": "démarrage auto",
		"S_SRV_K_FILE": "fichier",
		"S_SRV_K_ADDR": "adresse",
		"S_SRV_K_CHECK": "dernier test",
		"S_SRV_NEAR": "whisper-server.exe à côté de l’application",
		"S_SRV_NOADDR": "non défini",
		"S_SRV_NOCHECK": "jamais testé",
		"S_SRV_LOCAL_DLG": "Serveur de reconnaissance local",
		"S_SRV_ADDR": "Adresse du serveur",
		"S_SRV_ADDR_SUB": "adresse du whisper-server sur l’autre machine, port compris",
		"S_SRV_ON": "activé",
		"S_SRV_OFF": "désactivé",
		"S_SRV_K_THREADS": "threads CPU",
		"S_SRV_K_PORT": "port",
		"S_SRV_DOWN": "Reconnaissance indisponible",
		"S_SRV_DOWN_WHY": "le serveur de reconnaissance distant n’est pas configuré — renseignez son adresse dans les réglages",
		"S_SRV_DOWN_GO": "Ouvrir les réglages du serveur",
		"S_SRV_WARN_NOW": "La dictée ne fonctionne pas pour l’instant : le serveur distant est choisi, mais son adresse n’est pas renseignée.",
		"S_SRV_WARN_LATER": "Dès qu’un modèle Whisper sera choisi, la reconnaissance ne fonctionnera pas : l’adresse du serveur distant n’est pas renseignée.",
		"S_SAVED":      "Enregistré",
		"S_ABOUT_HTML": "<p><b>Voix → texte à la position du curseur.</b></p><p>Placez le curseur, maintenez le raccourci, parlez, relâchez — le texte s'insère.</p><p>Entièrement local et hors ligne. Technologies : <b>Go + WinAPI</b>, <b>WebView2</b>, <b>whisper.cpp</b>, <b>llama.cpp</b>, <b>miniaudio</b> ; modèles depuis Hugging Face.</p><p>Les logs ne dépassent jamais ~2 Mo.</p>",
		  "S_SEARCH": "Trouver un réglage…",
		"S_GRP_GENERAL": "Général", "S_GRP_SPEECH": "Traitement de la parole", "S_GRP_INFO": "Infos", "S_NAV_POST": "Post-traitement", "S_NAV_HELP": "Aide", "S_NAV_CONTACTS": "Contacts", "S_HIST_ADD": "Ajouter", "S_CONTACT_MAIL": "E-mail", "S_DICT_MODEL": "Modèle de reconnaissance", "S_LIB_ACC": "précision", "S_LIB_SPD": "vitesse",
		"S_HELP_TOC": "Sur cette page",
		"S_HELP_TOC_SHOW": "Afficher le sommaire — la fenêtre s’élargit",
		"S_HELP_TOC_HIDE": "Masquer le sommaire et rétablir la largeur",
		"S_CONTACT_TITLE": "Nous écrire",
		"S_ABOUT_DEPS": "Modules externes",
		"S_ABOUT_DEPS_HINT": "Du code tiers intégré à l’application, avec ses licences. Un clic sur le nom ouvre la page du projet.",
		"S_DEP_WHISPER": "exécute les modèles Whisper",
		"S_DEP_LLAMA": "post-traitement, modèles GGUF, traduction des sous-titres sur la carte graphique (llama-server-gpu.exe)",
		"S_DEP_VULKAN": "en-têtes et bibliothèque d'import du moteur pour la carte graphique ; l'environnement Vulkan lui-même vient avec le pilote graphique",
		"S_DEP_BERGAMOT": "le moteur de traduction léger sur le processeur (fast-translator.exe) et ses packs de langue",
		"S_DEP_SHERPA": "moteur de GigaAM, Parakeet, Canary, Qwen, Moonshine",
		"S_DEP_GGML": "bibliothèque de tenseurs dans whisper.cpp et llama.cpp",
		"S_DEP_ONNX": "exécute les modèles dans sherpa-onnx et, en tant qu'onnxruntime.dll à côté du programme, le modèle de fin de phrase dans punct-engine.exe",
		"S_DEP_WEBVIEW": "fenêtre des réglages sur WebView2",
		"S_DEP_WV2RT": "composant Windows qui dessine cette fenêtre",
		"S_DEP_MALGO": "capture du micro",
		"S_DEP_MINIAUDIO": "couche audio dans malgo",
		"S_DEP_WS": "liaison avec sherpa-server",
		"S_DEP_XSYS": "appels WinAPI depuis Go",
		"S_DEP_WINLOADER": "chargement des DLL dans go-webview2",
		"S_DEP_PLEX": "police de l’interface",
		"S_DEP_HF": "catalogue d’où viennent les modèles",
		"S_CONTACT_HINT": "Une question personnelle, par e-mail. Un bug ou une idée, mieux vaut les noter dans le dépôt : tout le monde les voit, et on voit ce qui en a été fait.",
		"S_CONTACT_REPO": "Dépôt",
		"S_CONTACT_ISSUES": "Bugs et idées",
		"S_CONTACT_WRITE": "Écrire",
		"S_CONTACT_OPEN": "Ouvrir",
		"S_CONTACT_REPORT": "Signaler",
		"S_CONTACT_COPY": "Copier",
		"S_CONTACT_MAIL_WHY": "Une question qui ne regarde pas tout le monde : un réglage, le travail, quelque chose de personnel.",
		"S_CONTACT_REPO_WHY": "Le code du programme, toutes les versions et comment le compiler soi-même.",
		"S_CONTACT_ISSUES_WHY": "Un bug ou une idée à la vue de tous, avec la réponse et ce qui a été fait.",
		"S_STATE_ACTIVE": "Reconnaît",
		"S_STATE_USED": "Modèles en service",
		"S_STATE_INST": "Installés localement",
		"S_STATE_INST_SUB": "modèles sur le disque, prêts à être affectés",
		"S_PRESETS": "Quel modèle pour quelle langue",
		"S_PRESETS_HINT": "Le modèle de la ligne « Auto » sert toutes les langues qui n’ont pas le leur — elles sont en gris dans la liste. Cliquez sur une langue pour lui en donner un. Ce même modèle reconnaît aussi la langue parlée quand aucune langue source n’est choisie.",
		"S_MFOLDER": "Votre propre modèle",
		"S_DICT_SAVE": "Enregistrer",
		"S_OWNM_SUB": "Ajoutez un modèle local de reconnaissance vocale",
		"S_OWNM_ONEFILE": "Un fichier",
		"S_OWNM_FOLDERF": "Dossier avec les fichiers du modèle",
		"S_OWNM_S1": "Ouvrez le dossier des modèles",
		"S_OWNM_S1S": "Dossier de destination :",
		"S_OWNM_S2": "Copiez le modèle",
		"S_OWNM_S2S": "Choisissez l’une des structures prises en charge",
		"S_OWNM_S3": "Redémarrez l’application",
		"S_OWNM_S3S": "Le modèle apparaît pour les langues qu’il prend en charge",
		"S_AS_AUTO": "comme la détection automatique",
		"S_REC_CHIP": "recommandé",
		"S_BACK_AUTO": "Revenir à la détection automatique",
		"S_LANGS_COUNT": "langues : %d",
		"S_LANGS_UNKNOWN": "langues : inconnues",
		"S_TR_EN": "traduit vers %d langues",
		"S_TR_LIST": "traduit : %s",
		"S_DL_GOING": "téléchargement :",
		"S_OPEN_FOLDER": "Ouvrir le dossier",
		"S_UNLOAD_GO": "Décharger",
		"S_UNLOADED": "Déchargé",
		"S_NOT_FOR_LANG": "%s ne reconnaît pas cette langue",
		"S_MANUAL_NOTE": "Téléchargement impossible depuis l’application — la licence interdit la redistribution. Téléchargez l’archive vous-même et décompressez-la dans models/moonshine-uk.",
		"S_MANUAL_LINK": "Télécharger soi-même",
		"S_HF_FIT": "seulement ceux qui conviennent à cet ordinateur",
		"S_HF_HIDDEN": "masqués : %s",
		"S_WIZ_SKIP_DL": "Télécharger plus tard",
		"S_WIZ_SKIP_NOTE": "Sans modèle, la dictée ne fonctionnera pas. Téléchargez-en un dans l’onglet « Modèles ».",
		"S_M_GIGAAM2": "la génération précédente du modèle russe : même vitesse, mais sans ponctuation",
		"S_M_MOONUK": "modèle ukrainien Moonshine : rapide et léger, sans ponctuation",
		"S_M_LOCAL": "trouvé dans le dossier models ; propriétés inconnues, donc pas de barres",
		"S_ALL_LANGS": "toutes les langues",
		"S_NAV_LIBRARY": "Modèles",
		"S_LIB_COUNT": "one:%d modèle|other:%d modèles",
		"S_LIB_NONE": "Rien n’est encore installé.",
		"S_LIB_GET": "Modèles à télécharger",
		"S_LIB_GET_ASR": "Pour la dictée et les sous-titres — des modèles qui transforment la voix en texte.",
		"S_LIB_GET_TRM": "Pour traduire les sous-titres — des modèles de traduction, nous recommandons %s.",
		"S_LIB_GET_MOVE": "Un modèle téléchargé passe dans « Modèles installés ».",
		"S_LIB_GET_ALL": "Tout ce que propose le programme est déjà installé.",
		"S_LIB_HF": "Recherche sur Hugging Face",
		"S_LIB_HF_HINT": "Pour le post-traitement — des modèles qui retouchent le texte. Trouvez un modèle et téléchargez-le : il apparaît dans « Modèles installés », et on l’active dans l’onglet « Post-traitement ».",
		"S_LIB_USE_DICT": "sert à la dictée : %s",
		"S_LIB_USE_DICT_SUBS": "sert à la dictée : %s, et aux sous-titres",
		"S_LIB_USE_SUBS": "sert aux sous-titres",
		"S_LIB_USE_POST": "sert au post-traitement",
		"S_LIB_USE_TR": "sert à traduire les sous-titres",
		"S_LIB_UNUSED": "inutilisé",
		"S_LIB_TURN_ON": "activer :",
		"S_LIB_DEL_USED": "Le modèle « %s » %s. Le supprimer ? Il faudra y choisir un autre modèle.",
		"S_LIB_DEL_LANGS": "Le modèle « %s » %s. Le supprimer ? Le modèle de « Auto » prendra sa place.",
		"S_LIB_DEL_NOAUTO": "Le modèle « %s » %s. Le supprimer ? Le modèle de « Auto » n'est pas installé — la dictée dans ces langues ne fonctionnera pas tant que vous ne l'aurez pas téléchargé.",
		"S_LIB_DEL_AUTO": "Le modèle « %s » %s. Le supprimer ? « Auto » passera à %s.",
		"S_LIB_DEL_LAST": "Le modèle « %s » %s. Le supprimer ? Il n’y a pas d’autre modèle de reconnaissance sur cet ordinateur — la dictée ne marchera plus tant que vous n’en téléchargerez pas un.",
		"S_JUMP_BLOCK": "Onglet « %s », bloc « %s »",
		"S_JUMP_CARD": "Onglet « %s », carte « %s »",
		"S_TERMS_PLATE": "Conditions d’utilisation ↗",
		"S_HF_CLEAR": "Effacer",
		"S_HF_HAVE": "installé",
		"S_LANG_GET_OTHER": "Télécharger un autre modèle :",
		"S_LANG_NONE": "Aucun modèle adapté sur cet ordinateur.",
		"S_NOT_INST_SIZE": "non installé · %s",
		"S_POST_FIND": "Trouver et télécharger un autre modèle :",
		"S_POST_DROP": "Supprimer un modèle inutile :",
		"S_POST_NONE": "Aucun modèle d’édition sur cet ordinateur.",
		"S_POST_FIND_ONE": "Trouver et télécharger un modèle :",
		"S_RAM_ABOUT": "≈%s de mémoire",
		"S_OVPOS_SCHEME_SUB": "cliquez sur l’écran — le bandeau s’y place",
		"S_OVDRAG": "Glissez-le où vous voulez",
		"S_OVMON": "Écran",
		"S_OVMON_SUB": "sur quel moniteur afficher le bandeau",
		"S_OVMON_CURSOR": "L’écran avec le curseur",
		"S_M_NEMOTRON": "écrit pendant que vous parlez : le texte apparaît sur le bandeau en direct ; 40 langues, ponctue d’elle-même",
		"S_M_TINY": "le plus petit et le plus rapide, pour les machines très modestes ; nettement moins précis",
		"S_STATE_LOADED": "En mémoire en ce moment",
		"S_STATE_WEEK": "Cette semaine",
		"S_ST_SUMMARY": "Résumé", "S_ST_OVERLAY": "Bandeau à l'écran", "S_ST_BEEP": "Signal sonore", "S_ST_AUTORUN": "Démarrage avec Windows", "S_ST_POST": "Post-traitement", "S_ST_LOCAL": "en local", "S_ST_CHECKED": "vérifié %s", "S_ST_GB": "%s Go", "S_ST_MB": "%s Mo", "S_ST_ON_M": "activé", "S_ST_OFF_M": "désactivé", "S_ST_MIC_OK": "le signal est bon", "S_ST_MIC_BAD": "le micro ne répond pas", "S_ST_CHECK": "Vérifier", "S_ST_RECOG": "reconnu par %s", "S_ST_VER": "Version %s", "S_ST_LATEST": "la plus récente", "S_ST_OUTDATED": "obsolète", "S_ST_UPD_OK": "vous avez la dernière version", "S_ST_UPD_DL": "Téléchargement de la mise à jour…",
		"S_ST_QUICK": "Réglages rapides",
		"S_ST_MODELS": "Modèles",
		"S_ST_READY": "Prêt à dicter",
		"S_ST_OFF": "Désactivé dans la zone de notification",
		"S_ST_OFF_SUB": "le raccourci ne fait rien tant que vous ne le réactivez pas",
		"S_ST_ENABLE": "Activer",
		"S_ST_GOTO": "Ouvrir ce réglage sur son onglet",
		"S_NAV_STATS": "Statistiques",
		"S_STATS_TODAY": "Aujourd'hui",
		"S_STATS_CARD_EMPTY": "Aucune dictée pour l'instant. Ici, vous verrez combien vous avez dicté et combien de temps vous avez gagné.",
		"S_STATS_AT_WPM": "one:à %d mot par minute|other:à %d mots par minute",
		"S_STATS_SUMMARY": "Bilan",
		"S_STATS_PERIOD": "Période",
		"S_STATS_PALL": "Depuis le début",
		"S_STATS_PW": "Semaine",
		"S_STATS_PM": "Mois",
		"S_STATS_PQ": "Trimestre",
		"S_STATS_PH": "Semestre",
		"S_STATS_PY": "Année",
		"S_STATS_PCUSTOM": "Période personnalisée",
		"S_STATS_IN_W": "Sur une semaine",
		"S_STATS_IN_M": "Sur un mois",
		"S_STATS_IN_Q": "Sur un trimestre",
		"S_STATS_IN_H": "Sur un semestre",
		"S_STATS_IN_Y": "Sur un an",
		"S_STATS_IN_ALL": "Depuis le début",
		"S_STATS_FROM": "du",
		"S_STATS_TO": "au",
		"S_STATS_FROM_A": "Début de la période",
		"S_STATS_TO_A": "Fin de la période",
		"S_STATS_BYWEEK": "Par semaine",
		"S_STATS_BYMONTH": "Par mois",
		"S_STATS_BYWEEK_HINT": "Mots par semaine ; la semaine en cours est mise en évidence",
		"S_STATS_CAL": "Choisir une date",
		"S_STATS_CAL_PREV": "Mois précédent",
		"S_STATS_CAL_NEXT": "Mois suivant",
		"S_STATS_CAL_TODAY": "Aujourd'hui",
		"S_STATS_WEEK_TIP": "Semaine %s : %s",
		"S_STATS_F_COUNT": "Dictées",
		"S_STATS_F_WORDS": "Mots",
		"S_STATS_F_SPEECH": "Minutes de parole",
		"S_STATS_F_SAVED": "Temps gagné",
		"S_STATS_PER": "one:≈ %d mot par dictée|other:≈ %d mots par dictée",
		"S_STATS_TODAY_N": "aujourd'hui %s",
		"S_STATS_WPM": "one:%d mot par minute|other:%d mots par minute",
		"S_STATS_WPM_LBL": "Si vous tapez",
		"S_STATS_WPM_SUB": "temps de frappe moins temps de parole",
		"S_STATS_WHY": "frappe %s − parole %s",
		"S_STATS_WHY_NONE": "la frappe %s ne dure pas plus que la parole %s",
		"S_STATS_BYDAY": "Par jour",
		"S_STATS_BYDAY_HINT": "Mots par jour ; aujourd'hui est mis en évidence",
		"S_STATS_BYMONTH_HINT": "Mots par mois ; le mois en cours est mis en évidence",
		"S_STATS_LANGS": "Langues",
		"S_STATS_LANGS_HINT": "Part des mots dans chaque langue",
		"S_STATS_APPS": "Programmes",
		"S_STATS_APPS_HINT": "Où vous avez dicté : part des mots",
		"S_STATS_OTHER": "Autres",
		"S_STATS_SPEED": "Vitesse",
		"S_STATS_SPEED_HINT": "Combien de temps le texte se fait attendre en moyenne après avoir relâché les touches",
		"S_STATS_SUBS": "Sous-titres",
		"S_STATS_LISTENED": "Écouté",
		"S_STATS_TRANSLATED": "Traduit",
		"S_STATS_TR_SHARE": "%s du temps",
		"S_STATS_PAIRS_HINT": "Traduction par paire de langues",
		"S_STATS_PRIVACY": "Les statistiques restent uniquement sur cet ordinateur : des nombres par jour, sans le texte des dictées.",
		"S_STATS_RESET": "Réinitialiser les statistiques",
		"S_STATS_RESET_ASK": "Réinitialiser toutes les statistiques ? Les nombres de tous les jours seront supprimés et ne pourront pas être récupérés.",
		"S_MT_STATS": "Réinitialisation des statistiques",
		"S_STATS_EMPTY_TITLE": "Aucune dictée pour l'instant",
		"S_STATS_EMPTY_SUB": "Maintenez le raccourci et parlez. Après la première dictée, cet onglet affichera les mots par jour, les langues, les programmes et la vitesse de reconnaissance.",
		"S_STATS_WORDS": "one:%d mot|other:%d mots",
		"S_STATS_DICTS": "one:%d dictée|other:%d dictées",
		"S_STATS_SEC": "%s s",
		"S_STATS_H": "%s h",
		"S_STATS_M": "%s min",
		"S_STATS_HM": "%s h %s min",
		"S_ST_HOTKEY_GO": "Changer le raccourci",
		"S_ST_UPD_LAST": "Version %s — la plus récente",
		"S_ST_UPD_HAVE": "La version %s est disponible",
		"S_ST_MEM": "%s Go libres sur %s",
		"S_ST_MEM_SUB": "en mémoire : %s · sur le disque : %s, %s Go",
		"S_ST_MEM_NONE": "rien",
		"S_ST_LANG": "Langue parlée",
		"S_ST_ASR": "Reconnaissance",
		"S_ST_ON": "activé",
		"S_ST_OFF_W": "désactivé",
		"S_ST_ON_F": "activée",
		"S_ST_OFF_F": "désactivée",
		"S_ST_ACTIVE": "active",
		"S_ST_IDLE": "non lancée",
		"S_ST_DISK": "sur le disque, %s",
		"S_ST_AUTORUN_SUB": "l'application ne démarrera pas toute seule",
		"S_ST_OVERLAY_SUB": "visible pendant l'enregistrement",
		"S_REPL_LANG": "Langue de la règle",
		"S_REPL_LANG_ALL": "toutes les langues",
		"S_M_CANARY": "anglais, allemand, espagnol, français — et traduit entre eux de lui-même",
		"S_M_QWEN3": "environ 30 langues, ponctue de lui-même ; le plus lourd et le plus précis du catalogue",
		"S_POSTAPI": "Serveur externe",
		"S_POST_HINT": "Corrige le texte reconnu selon vos prompts : retire les mots parasites, répare la ponctuation, change le style. Désactivé — le texte est inséré tel quel.",
		"S_POST_MODEL": "Modèle",
		"S_SRC_LOCAL": "Locale",
		"S_SRC_USED": "utilisée",
		"S_HF_GO": "Rechercher",
		"S_POSTAPI_HINT": "Vide par défaut — tout le post-traitement est local. Saisissez une adresse et les prompts s’exécutent sur un serveur externe : OpenAI, Groq, votre vLLM — tout ce qui a une API compatible.",
		"S_POSTAPI_URL": "Adresse",
		"S_POSTAPI_URL_SUB": "vide = le modèle local ; exemple : https://api.openai.com/v1",
		"S_POSTAPI_MODEL": "Modèle",
		"S_POSTAPI_KEY": "Clé API",
		"S_POSTAPI_KEY_SET": "clé enregistrée (chiffrée par Windows DPAPI)",
		"S_POSTAPI_KEY_NONE": "pas de clé",
		"S_POSTAPI_SAVE": "Enregistrer la clé",
		"S_POSTAPI_TIMEOUT": "Délai de réponse", "S_SEC_SHORT": "s",
		"S_POSTAPI_WARN": "⚠ Le texte reconnu de vos dictées partira vers cette adresse. Le son ne part jamais. La clé est stockée chiffrée.",
		"S_POSTAPI_ASK": "Envoyer le texte reconnu à %s ? Le son reste sur cet ordinateur, mais le texte le quittera.",
		"S_POSTAPI_BADGE": "serveur externe",
		"S_NOT_INSTALLED": "non installé",
		"S_NAV_STATE": "État", "S_NAV_DICT": "Commandes et comportement", "S_NAV_MIC": "Microphone", "S_NAV_MODELS": "Langues",
		"S_NAV_TEXT": "Règles", "S_NAV_TR": "Traduction", "S_NAV_SYSTEM": "Système", "S_NAV_ABOUT": "À propos",
		"S_STATE_HINT": "maintenez et parlez — le texte arrive là où se trouve le curseur",
		"S_STATE_PROC": "Post-traitement",
		"S_CHANGE_MODEL": "Changer", "S_PICK_MODEL": "Choisir", "S_STATE_GET": "Télécharger",
		"S_RETRY": "Réessayer", "S_BERR_OPEN": "Ouvrir les réglages du serveur",
		"S_STATE_LAST": "Dernière dictée", "S_STATE_COPY": "Copier", "S_STATE_MEM": "Mémoire",
		"S_STATE_MEM_SUB": "les modèles restent chargés, la première phrase part sans délai",
		"S_HOTMODE":       "Mode", "S_HOTMODE_HOLD": "maintenir", "S_HOTMODE_TOGGLE": "bascule",
		"S_SUB_HOTMODE": "maintenez les touches, ou appuyez une fois pour lancer et une fois pour arrêter",
		"S_SILENCE":     "Arrêter sur un silence", "S_SILENCE_MS": "Pause avant l'arrêt, ms",
		"S_SUB_SILENCE": "mode « bascule » : une fois que vous avez parlé, une pause termine l'enregistrement comme si vous appuyiez de nouveau sur les touches",
		"S_SUB_SILENCE_MS": "durée de silence tolérée ; l'enregistrement ne s'arrête jamais avant vos premiers mots",
		"S_SUB_MINMS":   "ignore les appuis accidentels",
		"S_SUB_ENTER":   "envoie le message aussitôt",
		"S_SUB_CLIP":    "les images et les fichiers reviennent tels quels",
		"S_SUB_TYPE":    "utile là où un champ refuse le collage",
		"S_SEC_OVERLAY": "Bandeau à l'écran",
		"S_MIC_CHECK":   "Vérifier le microphone", "S_MIC_CHECK_SUB": "trois secondes d'enregistrement, puis un verdict : niveau, saturation, présence de parole", "S_MIC_CHECKING": "Vérification…",
		"S_MCHECK": "Vérifier les modèles installés", "S_MCHECK_SUB": "compare les fichiers aux sommes de contrôle de référence ; un modèle endommagé doit être supprimé et retéléchargé", "S_MCHECK_GO": "Vérifier", "S_MCHECK_RUN": "Vérification…",
		"S_IDLE_UNLOAD": "Décharger les modèles en cas d'inactivité",
		"S_IDLE_UNLOAD_SUB": "si, pendant le temps choisi, il n'y a eu ni dictée ni sous-titres, les modèles libèrent la mémoire ; la dictée suivante recharge le modèle, et le texte arrive quelques secondes plus tard",
		"S_IDLE_NEVER": "ne pas décharger",
		"S_IDLE_5": "après 5 minutes",
		"S_IDLE_10": "après 10 minutes",
		"S_IDLE_30": "après 30 minutes",
		"S_IDLE_60": "après une heure",
		"S_HIST_INSERT": "Coller",
		"S_MIC": "Microphone", "S_MIC_DEFAULT": "Par défaut du système", "S_MIC_REFRESH": "Actualiser la liste",
		"S_MIC_LEVEL": "Niveau d'entrée", "S_MIC_QUIET": "silence",
		"S_SUB_THREADS": "plus de threads n'est pas toujours plus rapide — mesurez sur votre machine",
		"S_SEC_LLM":     "Modèle d'édition",
		"S_PUNCT":       "Ponctuation et majuscules", "S_SUB_PUNCT": "d'où viennent la ponctuation et les majuscules",
		"S_PUNCT_MODEL": "du modèle", "S_PUNCT_LLM": "par le modèle d'édition", "S_PUNCT_OFF": "retirer",
		"S_SUB_DICT": "Dictionnaire", "S_SUB_PROMPTS": "Prompts",
		"S_SUB_TRTARGET": "le texte y est traduit ; le dialogue sur le bandeau la propose en premier",
		"S_REMOTE_ABOUT": "Un serveur distant est configuré : l'audio y est envoyé, et la promesse ci-dessus ne tient pas tant qu'il est actif.",
		"S_UPD":          "Mises à jour", "S_UPD_CHECK": "Rechercher des mises à jour", "S_UPD_AUTO": "Vérifier au démarrage",
		"S_SUB_UPD":  "la seule requête réseau en dehors du téléchargement des modèles",
		"S_UPD_NONE": "Vous avez la dernière version", "S_BADGE_MODELS": "Modèles installés", "S_BADGE_MISS": "Un modèle n'est pas téléchargé", "S_BADGE_SYSTEM": "Avertissements à examiner", "S_BADGE_HIST": "Entrées dans l'historique", "S_LOG_OPEN": "Ouvrir le journal", "S_LOG": "Journal", "S_LOG_SUB": "tout ce que l'application écrit sur elle-même", "S_UPD_AVAIL": "La version %s est disponible.",
		"S_UPD_GO": "Mettre à jour", "S_UPD_ERR": "Échec de la vérification", "S_UPD_DL": "Téléchargement de la mise à jour…",
		"S_SEC_SERVICE": "Service", "S_SUB_AUTOSTART": "désactivez si vous lancez le serveur vous-même",
		"S_SUB_PORT":    "la reconnaissance redémarre toute seule",
		"S_MODEL_READY": "Modèle téléchargé — choisissez-le pour basculer",
		"S_FIT_OK":      "tient", "S_FIT_WARN": "juste", "S_FIT_BAD": "mémoire insuffisante", "S_RAM": "Mémoire de l'ordinateur :",
		"S_HF_PH":       "Nom du modèle — par ex. qwen2.5 instruct",
		"S_NO_LLM":      "Aucun modèle installé pour l'instant — trouvez-en un dans le champ de recherche ci-dessous.",
		"S_NO_LLM_PROF": "Les prompts deviennent disponibles dès qu’un modèle est installé — le bloc « Modèle » en haut de cet onglet.",
		"S_UPDATED":     "Dernière mise à jour du modèle", "S_PROF_EDIT": "Modifier", "S_PROF_CLOSE": "Replier",
		"S_CONFIRM_DEL": "Supprimer le modèle « %s » ? Il pourra être téléchargé à nouveau.", "S_FREE": "libre",
		"S_REMOTE_WARN":    "L'audio sera envoyé à ce serveur. Le mode local est désactivé.",
		"S_REMOTE_ASK":     "L'audio ne sera plus traité sur cet ordinateur : il sera envoyé à %s. Activer le mode distant ?",
		"S_REMOTE_BADGE":   "DISTANT",
		"S_OK":             "Oui", "S_CANCEL": "Annuler", "S_DL_START": "Télécharger", "S_DL_CANCEL": "Annuler le téléchargement",
		"S_DL_ASK":    "Le modèle « %s » n'est pas téléchargé (%s). Commencer le téléchargement ?",
		"S_NOT_FOUND": "rien",   "S_AUTHOR_HTML": "<p style=\"font-size:15px;letter-spacing:2px\"><b>Vitalii Yemets</b></p>" +
			"<p>Auteur et développeur de {app} — un outil de dictée local pour Windows : la voix devient du texte à l'endroit du curseur, sans nuage ni abonnement.</p>" +
			"<p>Le projet est ouvert : code source, chaîne de compilation et versions récentes sont sur GitHub.</p>" +
			"<ul>" +
			"<li>Dépôt : <span class=\"lnk\" onclick=\"appRepoLink()\">github.com/Vitalii-Yemets/holdtotype</span></li>" +
			"<li>Profil de l'auteur : <span class=\"lnk\" onclick=\"appAuthorLink()\">github.com/Vitalii-Yemets</span></li>" +
			"</ul>" +
			"<p>Un bug ou une idée — ouvrez une issue dans le dépôt.</p>",
		"S_HELP_HTML": "<p class=\"wh\" id=\"s-what\">Ce que c'est</p>" +
			"<p>Vous parlez, et les mots apparaissent là où clignote le curseur. Comme si vous les aviez tapés, en plus rapide.</p>" +
			"<p class=\"hdim\">Concrètement, cela se passe ainsi. Vous cliquez dans un champ où vous tapez d'habitude : un e-mail, un chat, une barre de recherche, un document. Vous maintenez deux touches et dites une phrase de votre voix normale. Vous relâchez. Une seconde plus tard, la phrase est dans le champ. Pas besoin de changer de fenêtre ni de copier quoi que ce soit : l'application fonctionne par-dessus n'importe quel programme et attend ses touches en arrière-plan.</p>" +
			"<p class=\"hdim\">Tout le travail est fait par votre ordinateur. Votre voix n’est pas enregistrée : elle vit quelques secondes en mémoire, devient du texte et disparaît. L’application ne va sur internet que pour télécharger un modèle, le modèle de traduction ou un pack de langue, chercher un modèle sur Hugging Face, et pour vérifier si une nouvelle version est sortie ; cette vérification peut être coupée. Le reste ne passe par le réseau que si vous avez vous-même choisi un serveur externe pour la reconnaissance, le post-traitement ou la traduction des sous-titres.</p>" +
			"<p class=\"hdim\">Le mot « modèle » reviendra souvent plus bas. C'est simplement un fichier qui sait déchiffrer la parole. Il se télécharge une fois et reste dans un dossier à côté de l'application ; plus il est gros, mieux il entend et plus il est lent. Les modèles se téléchargent, se déchargent de la mémoire et se suppriment dans l’onglet « Modèles » ; dans les onglets « Langues », « Post-traitement » et « Sous-titres, traduction », on les choisit seulement parmi les modèles installés.</p>" +
			"<p class=\"wh\" id=\"s-flow\">Ce qui se passe quand vous relâchez les touches</p>" +
			"<div class=\"hflow\">" +
			"<span>enregistrement</span><em>→</em><span>reconnaissance</span><em>→</em><span>remplacements</span><em>→</em><span>commandes</span><em>→</em><span>traduction</span><em>→</em><span>édition</span><em>→</em><span>insertion</span>" +
			"</div>" +
			"<p>En général, cela prend une ou deux secondes, et il est inutile de connaître les étapes. Mais si un jour le texte ne sort pas comme vous l'attendiez, cette chaîne permet de voir facilement quelle étape l'a modifié.</p>" +
			"<ul>" +
			"<li><b>Enregistrement.</b> Tant que les touches sont maintenues, l'application écoute le microphone. Elle ignore un appui trop court, pour qu'une touche effleurée par erreur ne lance pas de dictée.</li>" +
			"<li><b>Reconnaissance.</b> La voix devient des lettres. C'est le travail d'un modèle. Le russe est en général confié à GigaAM, le polonais à Parakeet, la plupart des autres langues à Nemotron, et Whisper prend en charge les langues restantes ainsi que la traduction ; ce ne sont que des noms, et vous n'avez pas à les choisir vous-même.</li>" +
			"<li><b>Remplacements.</b> Votre liste personnelle « entendu → voulu ». Si le modèle s'obstine à écrire « git hub » au lieu de « GitHub », vous le corrigez une fois, et ensuite la correction se fait toute seule.</li>" +
			"<li><b>Commandes.</b> Quelques phrases fonctionnent comme des boutons. Dites « nouvelle ligne », et le texte passe à la ligne, sans que ces mots eux-mêmes arrivent dans le champ.</li>" +
			"<li><b>Traduction.</b> Si vous l'avez activée, vous parlez une langue et le texte arrive dans une autre.</li>" +
			"<li><b>Édition.</b> Une étape facultative. Un deuxième modèle met le texte au propre : il retire les « euh » et les « en fait », place les virgules, donne à la formulation un ton professionnel.</li>" +
			"<li><b>Insertion.</b> Le texte arrive dans le champ. Ce qui se trouvait dans votre presse-papiers avant la dictée y est remis.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Pendant tout ce temps, un bandeau étroit en bas de l'écran affiche le nom de l'étape en cours. Il vous montre d'un coup d'œil que l'application travaille et qu'elle n'est pas bloquée.</p>" +
			"<p class=\"hdim\">Si les modèles ont été déchargés de la mémoire, par un bouton ou après une inactivité, l’enregistrement démarre quand même dès l’appui, et la reconnaissance se fait dès que le modèle est chargé : pendant ce temps la barre montre le chargement, et le texte arrive quelques secondes plus tard que d’habitude.</p>" +
			"<p class=\"wh\" id=\"s-first\">Premier lancement</p>" +
			"<p>Au premier démarrage, l'application vous guide en trois étapes. Cela prend une minute, et ensuite vous pouvez dicter.</p>" +
			"<ul>" +
			"<li><b>Dans quelle langue vous allez dicter.</b> La question la plus importante : d'après votre réponse, l'application choisit elle-même un modèle adapté et le télécharge en arrière-plan, avec la progression affichée. Si cette langue diffère de celle de la fenêtre, une ligne apparaît juste là pour changer aussi la langue de l'interface.</li>" +
			"<li><b>Essai.</b> Le raccourci clavier (par défaut Ctrl et la touche Windows ; pour le changer, appuyez sur ce qui est confortable à maintenir d'une main), le microphone avec une barre de niveau en direct, et un champ où dicter une phrase d'essai. Si la barre ne bouge pas quand vous parlez, ce n'est pas le bon microphone qui est choisi. Le champ s'anime dès que le modèle est en place.</li>" +
			"<li><b>C'est prêt.</b> L'interrupteur « Démarrer avec Windows », et l'assistant est terminé.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Vous pouvez passer n'importe quelle étape et y revenir plus tard : tout cela se trouve aussi dans les réglages. Le modèle continue de se télécharger en arrière-plan, même si vous passez à la suite ou terminez l'assistant avant la fin. Si vous voulez refaire l'assistant, lancez l'application en ajoutant <code>-wizard</code>. Après une mise à jour, il ne réapparaît pas.</p>" +
			"<p class=\"wh\" id=\"s-overlay\">Le bandeau en bas de l'écran</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hpill\"><span class=\"hdot\"></span><span>Parlez…</span><span class=\"hbars\"><i style=\"height:6px\"></i><i style=\"height:13px\"></i><i style=\"height:9px\"></i><i style=\"height:16px\"></i><i style=\"height:7px\"></i><i style=\"height:12px\"></i></span><span>✕</span></div>" +
			"<div class=\"hcap\">c'est ainsi que l'application montre qu'elle vous entend</div>" +
			"</div>" +
			"<p>Pendant la dictée, c'est la seule chose visible à l'écran. Le bandeau est petit, n'intercepte pas la souris et ne gêne pas votre travail : il vous dit simplement ce qui arrive à votre phrase en ce moment.</p>" +
			"<ul>" +
			"<li><b>« Parlez… »</b> L'enregistrement est en cours. Les barres à côté bougent au rythme de votre voix. Si elles restent immobiles, on ne vous entend pas, et il est inutile de continuer à parler.</li>" +
			"<li><b>« Reconnaissance… »</b> Vous avez relâché les touches, le modèle travaille. En général une ou deux secondes. La toute première dictée après le lancement est plus longue : c'est à ce moment que le modèle se charge en mémoire.</li>" +
			"<li><b>« Traduction… »</b> La traduction est en cours.</li>" +
			"<li><b>« Édition : Cleanup (1/2) »</b> Le deuxième modèle retouche le texte. Vous voyez quelle consigne est en train d'être appliquée et combien il y en a en tout.</li>" +
			"<li><b>« Inséré : 128 caractères »</b> C'est fait, le texte est déjà dans le champ. Le bandeau s'éteint tout seul au bout de quelques secondes.</li>" +
			"<li><b>La croix.</b> Vous avez changé d'avis ? Cliquez dessus à n'importe quelle étape. L'enregistrement est jeté, et rien n'arrive dans le champ.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Le bandeau peut être désactivé, placé dans n'importe quel coin, attaché au curseur ou simplement déplacé à la souris là où il ne gêne pas. Cela se règle dans l'onglet « Commandes et comportement ».</p>" +
			"<p class=\"wh\" id=\"s-state\">L'écran « État »</p>" +
			"<p>Cet écran répond à une seule question : pouvez-vous dicter tout de suite ? Sinon, il dit pourquoi et propose un bouton qui mène là où cela se répare. Le premier bloc est « Résumé » : prêt à dicter ou non, sous-titres, version, mémoire et statistiques. Chaque saut dans la fenêtre des réglages, bouton, flèche ou plaque, ouvre le bon onglet et met en évidence pendant quelques secondes l’endroit où il mène, comme la recherche dans les réglages met en évidence ce qu’elle a trouvé.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hcard\"><span class=\"hled\"></span><div class=\"ht\"><b>Prêt à dicter</b><span>maintenez et parlez — le texte arrive là où se trouve le curseur</span></div><span class=\"hkey\">ctrl</span><span style=\"color:var(--dim)\">+</span><span class=\"hkey\">win</span></div>" +
			"<div class=\"hcap\">le carré vert signifie que l'application écoute ses touches</div>" +
			"</div>" +
			"<p>La carte du haut existe en trois versions. <b>Verte</b> : tout va bien, avec un rappel des touches à côté. <b>Jaune</b> : vous avez désactivé l'application depuis son icône dans la zone de notification, près de l'horloge, et les touches ne font rien tant que vous n'appuyez pas sur « Activer », directement sur la carte. <b>Rouge</b> : les réglages se contredisent. La reconnaissance sur un autre ordinateur est choisie, mais aucune adresse n'est indiquée. Sur la carte rouge, le bouton « Ouvrir les réglages du serveur » mène au choix du serveur dans l’onglet « Système ».</p>" +
			"<p>En dessous se trouve ce qu'on regarde d'habitude en passant :</p>" +
			"<ul>" +
			"<li><b>Sous-titres.</b> La carte juste sous celle du haut : si les sous-titres sont arrêtés, chargent leur modèle, tournent ou redémarrent, avec le modèle et la façon dont arrive le texte, leur raccourci s'il y en a un, un bouton qui les démarre ou les arrête, et une flèche vers l'onglet « Sous-titres, traduction ». En dessous, les interrupteurs « Traduction » et « Enregistrer la transcription » et trois petites cartes de disposition, les mêmes que dans l'onglet « Sous-titres, traduction » : sur deux lignes, sur deux colonnes ou traduction seule. Tant que l'interrupteur « Enregistrer la transcription » est activé, ce qui est entendu et sa traduction sont écrits dans des fichiers texte. Il agit tout de suite, même pendant que les sous-titres tournent. Le bouton « Démarrer manuellement » lance les sous-titres d’ici même ; s’ils n’ont pas de raccourci, le bouton « Attribuer… » est à sa place et en définit un. Quand les sous-titres écoutent des programmes choisis ou aussi le micro, la ligne sous le titre les nomme — « écoutent Zoom Meetings et le micro » — et quand aucun programme choisi ne joue de son, elle dit ce que les sous-titres attendent.</li>" +
			"<li><b>Version.</b> Le numéro de version et le bouton « Vérifier », qui demande si une version plus récente est sortie. Si c’est le cas, l’application le dit ici même.</li>" +
			"<li><b>Mémoire.</b> Combien il en reste de libre, quel modèle s'y trouve en ce moment et combien de place tous les modèles prennent sur le disque. Le bouton « Décharger » libère la mémoire immédiatement, par exemple avant un jeu gourmand. La dictée suivante n'est pas perdue : l'enregistrement commence aussitôt, le modèle se charge pendant ce temps, et le texte arrive quelques secondes plus tard.</li>" +
			"<li><b>Statistiques.</b> La carte sous la version et la mémoire : combien de mots et de dictées aujourd'hui et sur la période choisie, combien de temps cette période a fait gagner à votre vitesse de frappe et, sous les nombres, des barres de mots sur la période. La période se choisit avec les boutons de l'en-tête de la carte : « Semaine », « Mois », « Trimestre », « Semestre », « Année », « Depuis le début » et « Période personnalisée » ; c'est le même choix que dans l'onglet « Statistiques », et le programme le retient. « Période personnalisée » ouvre l'onglet, où l'on fixe les dates. Avant la première dictée, elle ne contient qu'une ligne qui dit ce qui apparaîtra ici. La flèche ouvre l'onglet « Statistiques ».</li>" +
			"<li><b>Réglages rapides.</b> Cinq cartes avec l'essentiel : microphone, langue, bandeau, son, démarrage avec Windows. Elles montrent comment c'est réglé en ce moment, et la flèche mène à l'onglet où cela se change. Il n'y a volontairement pas d'interrupteurs ici, pour que rien ne bascule par mégarde.</li>" +
			"<li><b>Modèles.</b> Ce qui est installé, ce qui fonctionne en ce moment, de quelles langues chacun s'occupe et ce qui dort simplement sur le disque.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-system\">L'onglet « Système »</p>" +
			"<p>L'apparence de l'application, ses rapports avec Windows et quelques boutons de service. Dans la vie de tous les jours, on vient ici à peu près une fois par an.</p>" +
			"<p class=\"hsub\">À quoi ressemble l'application</p>" +
			"<p>Trois lignes : langue de l'interface, design et couleur. Elles n'ont aucun effet sur le fonctionnement.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Langue de l'interface</td><td>La langue de la fenêtre des réglages et des textes du bandeau. Elle n'a rien à voir avec la langue de dictée : la fenêtre peut être en français pendant que vous dictez en anglais.</td></tr>" +
			"<tr><td>Design</td><td>L'allure générale. Il y en a sept : « Éditeur » (par défaut : gris foncé et bleu), « Fluent » (comme les Paramètres de Windows 11), « Studio » (graphite et orange, presque sans arrondis), « Doux » (lilas clair, arrondi), « Document » (papier et bleu), « Néon » (violet avec un dégradé du rose au turquoise) et « Terminal » (lettres vertes sur fond noir, crochets autour des boutons). Les sept utilisent la même police, IBM Plex Mono. On le choisit avec une carte : chacune montre une petite fenêtre dans ce design et son nom, et la fenêtre des réglages change aussitôt.</td></tr>" +
			"<tr><td>Couleur</td><td>Une teinte réservée à « Terminal » : vert, ambre, bleu, rose. Le bandeau et l'icône de la zone de notification prennent la même couleur. Les autres designs ont leurs propres couleurs, et la ligne est masquée.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Démarrage et mises à jour</p>" +
			"<p>C'est ici que vous décidez si l'application démarre avec le système et si elle guette les nouvelles versions.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Démarrer avec Windows</td><td>L'application se lance à l'ouverture de votre session et attend vos touches. C'est une entrée ordinaire dans la liste de démarrage, la même que celle que vous pourriez y ajouter vous-même.</td></tr>" +
			"<tr><td>Vérifier au démarrage</td><td>Une fois, au démarrage, l'application demande si une version plus récente est sortie. En dehors du téléchargement des modèles, elle ne va jamais sur internet. Désactivez cette option, et vous suivrez vous-même la sortie des nouvelles versions.</td></tr>" +
			"<tr><td>Mises à jour</td><td>Le bouton « Rechercher des mises à jour » vérifie tout de suite. S’il y a une version plus récente, l’application la télécharge et l’installe par-dessus : réglages, modèles et historique restent en place.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Service</p>" +
			"<p>Trois boutons pour le cas où quelque chose s'est mal passé.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Journal</td><td>Le bouton « Ouvrir le journal » ouvre le fichier où l’application note ce qu’elle a fait : quel modèle a démarré, combien de temps a pris la reconnaissance, quand des modèles ont été déchargés, où une erreur s’est produite. La raison est en général écrite en mots, pas en codes. Le fichier ne grossit pas sans fin : l’ancien laisse la place au nouveau.</td></tr>" +
			"<tr><td>Relire config.json</td><td>Tous les réglages tiennent dans un seul fichier texte à côté de l'application. Si vous l'avez modifié à la main ou rapporté d'un autre ordinateur, ce bouton prend en compte les changements sans redémarrage.</td></tr>" +
			"<tr><td>Réinitialiser les réglages</td><td>Remet tout comme après l'installation. Les modèles téléchargés et l'historique restent en place : seuls les réglages sont effacés.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Serveur de reconnaissance</p>" +
			"<p>La parole est traitée par un petit programme à part. D'habitude, il se trouve à côté de l'application, démarre tout seul, et vous n'avez pas à vous en soucier. Mais il peut aussi être installé sur un autre ordinateur : par exemple sur la machine de la maison, qui a une carte graphique puissante, pendant que vous dictez depuis un portable léger. Le choix se fait avec la marque sur une carte.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"srccard on\"><h3 class=\"srchead\"><span class=\"hpick on\"></span>Sur cet ordinateur</h3><div class=\"sum\"><div class=\"sumrow\"><span class=\"sumk\">threads CPU</span><span class=\"sumv\">4</span></div><div class=\"sumrow\"><span class=\"sumk\">démarrage auto</span><span class=\"sumv\">activé</span></div><div class=\"sumrow\"><span class=\"sumk\">port</span><span class=\"sumv\">8910</span></div><div class=\"sumrow\"><span class=\"sumk\">fichier</span><span class=\"sumv off\">whisper-server.exe à côté de l’application</span></div></div><div class=\"acts\"><button type=\"button\" class=\"mini\" tabindex=\"-1\">Modifier</button></div></div>" +
			"<div class=\"hcap\">la carte choisie est mise en évidence</div>" +
			"</div>" +
			"<p>Le bouton « Modifier » ouvre une fenêtre avec quatre réglages. Ils ont tous des valeurs par défaut, et vous pouvez presque toujours les laisser tels quels.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Threads CPU</td><td>Combien de cœurs du processeur donner à la reconnaissance. Plus de cœurs, c'est plus rapide, mais seulement jusqu'à un certain point : au-delà, on ne gagne plus rien, et les autres programmes commencent à ralentir.</td></tr>" +
			"<tr><td>Démarrer whisper-server automatiquement</td><td>L'application lance elle-même le moteur de reconnaissance. Il n'y a qu'une raison de désactiver cette option : vous le lancez à la main et ne voulez pas que l'application s'en mêle.</td></tr>" +
			"<tr><td>Port</td><td>Le numéro par lequel l'application parle au moteur de reconnaissance à l'intérieur de votre propre ordinateur. Il n'est pas visible de l'extérieur. Ne le changez que si un autre programme a pris ce numéro.</td></tr>" +
			"<tr><td>Chemin de whisper-server</td><td>L'endroit où se trouve le moteur de reconnaissance. Il se remplit tout seul. N'écrivez le vôtre que si vous l'avez délibérément placé ailleurs : sinon, dès que vous déplacerez le dossier, la dictée ne démarrera plus.</td></tr>" +
			"</table>" +
			"<p>La deuxième carte n'a qu'un réglage : l'adresse de l'ordinateur sur le réseau, par exemple <code>http://192.168.1.50:8080</code>. Sachez que dans ce cas votre voix enregistrée part vers cette machine, et qu'avec une adresse ordinaire elle circule sans chiffrement. Sur un réseau domestique, cela ne pose pas de problème ; par internet, mieux vaut ne pas travailler ainsi. Le bouton « Tester la connexion » de cette carte vérifie que l’autre ordinateur répond.</p>" +
			"<div class=\"hbad\">Si « Sur un autre ordinateur » est choisi sans qu'une adresse soit renseignée, et que votre langue est servie par Whisper, la dictée ne fonctionnera pas. L'application le signale par une carte rouge sur « État », une marque rouge à côté de « Système » et une ligne en bas de la fenêtre.</div>" +
			"<p class=\"wh\" id=\"s-library\">L'onglet « Modèles »</p>" +
			"<p>Tous les modèles de l'application sont réunis ici : ceux déjà présents sur l'ordinateur et ceux que l'on peut télécharger. Dans les autres onglets, on choisit seulement parmi les modèles installés.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Modèles installés</td><td>Chaque modèle est une ligne : le nom, ce à quoi il sert en ce moment, précision et vitesse, la taille. Un modèle en mémoire porte la plaque « en mémoire » et une icône de déchargement : sur un modèle de reconnaissance elle décharge la reconnaissance, sur un modèle éditeur seulement celui-ci. La croix supprime un modèle, mais l’application demande d’abord, et la question dit ce qui se passera ensuite. Un modèle qui ne sert nulle part est simplement supprimé. Les langues qu’un modèle servait passent au modèle de « Auto » ; s’il n’est pas sur l’ordinateur, la question prévient que la dictée dans ces langues ne marchera pas tant que vous ne l’aurez pas téléchargé. Si c’est le modèle de « Auto » lui-même qu’on supprime, « Auto » passe à un autre modèle installé, et s’il n’y en a pas, la dictée ne marchera pas tant que vous n’en aurez pas téléchargé un nouveau. Un modèle inutilisé affiche une plaque qui mène là où on l’active.</td></tr>" +
			"<tr><td>Modèles à télécharger</td><td>Les modèles de reconnaissance pour la dictée et les sous-titres, les modèles de traduction des sous-titres et le modèle Horizon Punctuation Small, qui trouve la fin de la phrase pour « Traduire des phrases entières ». Un modèle de traduction indique la mémoire de carte graphique qu'il prend et s'il tient dans la vôtre ; celui qui ne tient pas ne peut pas être téléchargé. La plaque « Conditions d’utilisation » ouvre les conditions de ce modèle-là. La flèche télécharge un modèle, la croix annule le téléchargement ; un modèle téléchargé passe dans « Modèles installés ».</td></tr>" +
			"<tr><td>Recherche sur Hugging Face</td><td>Les modèles d'édition pour le post-traitement. Tapez un nom et appuyez sur Entrée ou sur la loupe ; la croix efface la recherche. Un modèle téléchargé apparaît parmi les modèles installés, et on l'active dans l'onglet « Post-traitement ».</td></tr>" +
			"<tr><td>Votre propre modèle</td><td>Si vous avez votre propre modèle de reconnaissance, posez-le dans le dossier des modèles et relancez l’application : il apparaît dans les listes des langues qu’il comprend. Le bouton « Ouvrir le dossier » ouvre le dossier des modèles ; le bloc montre aussi quels fichiers il faut pour Whisper et pour sherpa-onnx.</td></tr>" +
			"<tr><td>Décharger les modèles en cas d'inactivité</td><td>Si, pendant le temps choisi — 5, 10 ou 30 minutes ou une heure —, il n'y a eu ni dictée ni sous-titres, le programme décharge de la mémoire tous les modèles chargés : la reconnaissance et le modèle éditeur. C'est la même chose que le bouton « Décharger » sur « État » : la dictée suivante est enregistrée aussitôt, le modèle se charge pendant ce temps, et le texte arrive quelques secondes plus tard. Par défaut, les modèles restent chargés.</td></tr>" +
			"<tr><td>Vérifier les modèles installés</td><td>Compare les fichiers téléchargés aux sommes de contrôle de référence. Utile si la connexion a été coupée pendant un téléchargement ; un modèle endommagé doit être supprimé et retéléchargé.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-mic\">L'onglet « Microphone »</p>" +
			"<p>Plus de la moitié des dictées ratées ne viennent ni du modèle ni des réglages, mais du microphone : ce n'est pas le bon qui est écouté, ou l'on vous entend à peine. Cet onglet réunit tout ce qu'il faut pour le vérifier en trente secondes.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Microphone</td><td>Quel appareil écouter. L'option « Par défaut du système » signifie « celui qui est choisi dans Windows », ce qui est pratique si vous travaillez tantôt avec un casque, tantôt sans : l'application suit le système toute seule.</td></tr>" +
			"<tr><td>Actualiser la liste</td><td>Utile si vous avez branché un casque après le lancement de l'application : la liste est relue.</td></tr>" +
			"<tr><td>Niveau d'entrée</td><td>Une barre en direct. Dites quelque chose : les barres doivent bouger nettement. Si elles ne bougent pas, le microphone est coupé dans Windows, ou ce n'est pas le bon qui est choisi.</td></tr>" +
			"<tr><td>Vérifier le microphone</td><td>Trois secondes d'enregistrement et un verdict en mots simples : le niveau est-il suffisant, y a-t-il de la saturation (quand le son « grésille » parce que le micro est trop près) et entend-on bien de la parole. Elle se lance avec le bouton « Test ».</td></tr>" +
			"<tr><td>Signaux sonores</td><td>Un son bref au début et à la fin de l'enregistrement. Particulièrement utile si vous avez désactivé le bandeau : on entend au moins que l'enregistrement a commencé.</td></tr>" +
			"<tr><td>Son du signal</td><td>Quel son exactement : voix de Windows, clochette, marimba et quelques autres. Le bouton à côté joue le son choisi, pour que vous n'ayez pas à deviner d'après le nom.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-hist\">L'onglet « Historique »</p>" +
			"<p>L'historique est la liste de ce que vous avez dicté. Le texte seulement : la voix n'est jamais enregistrée, nulle part. Par défaut, il est désactivé, et c'est voulu : les dictées contiennent souvent des choses personnelles.</p>" +
			"<p>Il vaut la peine de l'activer si vous vous êtes déjà retrouvé dans l'une de ces situations : vous avez collé un texte dans la mauvaise fenêtre et il a été perdu ; vous devez répéter une longue phrase ; vous voulez retrouver ce que vous avez dicté hier et l'envoyer à nouveau.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Durée de conservation</label><span class=\"hnum\"><span class=\"hfld\">7</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span><span class=\"hfld\">jours</span></div>" +
			"<div class=\"hrow\"><label>Combien d'entrées conserver</label><span class=\"hnum\"><span class=\"hfld\">200</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span></div>" +
			"<div class=\"hcap\">la durée se règle en minutes, en heures ou en jours, avec n'importe quel nombre</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Conserver l'historique des dictées</td><td>L'interrupteur principal. Désactivé, plus aucune nouvelle entrée n'apparaît, et les anciennes sont effacées.</td></tr>" +
			"<tr><td>Durée de conservation</td><td>Au bout de combien de temps une entrée disparaît toute seule. Vous pouvez mettre cinq minutes si l'historique ne vous sert qu'au cas où un texte se colle au mauvais endroit, ou bien trente jours.</td></tr>" +
			"<tr><td>Combien d'entrées conserver</td><td>Une deuxième limite, en nombre. Elle agit avec la première : celle qui est atteinte d'abord l'emporte. Avec « 7 jours et pas plus de 50 », la cinquante et unième entrée chasse la plus ancienne, même si la semaine n'est pas encore écoulée.</td></tr>" +
			"<tr><td>Ne jamais enregistrer depuis ces programmes</td><td>Une liste d'exceptions. Tout ce que vous dictez dans ces fenêtres (une banque, un gestionnaire de mots de passe, un chat professionnel) reste hors de l'historique, tandis que la dictée elle-même fonctionne normalement. Vous pouvez choisir un programme dans la liste des fenêtres ouvertes, sans chercher le nom de son fichier. Le bouton « Ajouter un programme » ouvre une fenêtre : écrivez le nom du programme, keepass.exe par exemple, ou choisissez-le parmi ceux qui sont ouverts.</td></tr>" +
			"</table>" +
			"<p>Avec chaque entrée, vous pouvez faire quatre choses. <b>Copier</b> : le texte va dans le presse-papiers. <b>Coller</b> : l'application vous demande de montrer où. Cliquez dans le champ voulu, dans n'importe quel programme, et le texte s'y place. <b>Supprimer</b> : retire cette seule entrée. <b>Chercher</b> : la recherche porte à la fois sur le texte et sur le nom du programme. Le bouton « Vider » efface tout d'un coup, c'est pourquoi il demande une confirmation.</p>" +
			"<p class=\"hdim\">À droite de chaque entrée est indiqué quand elle disparaîtra, par exemple « jusqu'au 7 sept. », et le dernier jour cette mention devient jaune.</p>" +
			"<p class=\"wh\" id=\"s-dict\">L'onglet « Commandes et comportement »</p>" +
			"<p>Comment la dictée démarre et comment le texte arrive dans le champ. On vient ici quand quelque chose ne marche pas comme on le voudrait : les touches sont peu pratiques, le texte n'apparaît pas, Entrée est pressée toute seule.</p>" +
			"<p class=\"hsub\">Touches</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Raccourci clavier</td><td>Appuyez sur « Changer… » et maintenez ce qui vous convient. L'application intercepte cette combinaison dans tout le système, donc n'en prenez pas une déjà utilisée, comme Ctrl+C. Les combinaisons avec la touche Windows sont les moins souvent prises. Une langue peut aussi avoir son propre raccourci, défini dans l’onglet « Langues ».</td></tr>" +
			"<tr><td>Mode</td><td>Avec « maintenir », l'enregistrement dure tant que les touches sont enfoncées : vous relâchez, et la phrase part au traitement. Avec « bascule », le premier appui lance l'enregistrement et le second l'arrête. Le second mode convient aux longs monologues, quand la main se fatigue de tenir les touches.</td></tr>" +
			"<tr><td>Arrêter sur un silence</td><td>Uniquement en mode « bascule ». Une fois que vous avez dit quelque chose, une pause de la durée réglée dans « Pause avant l'arrêt, ms » termine l'enregistrement d'elle-même, comme si vous aviez appuyé de nouveau sur le raccourci, et le bandeau affiche « Arrêté sur un silence ». L'enregistrement ne s'arrête jamais avant vos premiers mots : vous pouvez donc rassembler vos idées après avoir appuyé ; si vous ne dites rien du tout, la limite « Enreg. max, s » y met fin quand même. Avec « Appuyer Entrée après insertion (envoi auto) » activé, une pause envoie le message : choisissez alors une pause plus longue.</td></tr>" +
			"<tr><td>Enreg. min, ms</td><td>La durée en dessous de laquelle un appui compte comme accidentel. Effleurez les touches une fraction de seconde, et l'application reste muette au lieu d'insérer un bout de mot.</td></tr>" +
			"<tr><td>Enreg. max, s</td><td>Une sécurité contre une touche oubliée : l'enregistrement s'arrête tout seul au lieu d'enregistrer dans le vide pendant une demi-heure.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Comment le texte est inséré</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Appuyer Entrée après insertion (envoi auto)</td><td>Le texte n'est pas seulement inséré, il est envoyé aussitôt : le message part, la recherche se lance. Dans une messagerie, cela vous épargne un geste ; dans un e-mail ou un document, cela gênera presque à coup sûr.</td></tr>" +
			"<tr><td>Restaurer le presse-papiers après insertion</td><td>L'insertion passe par le presse-papiers, et l'application y remet ce qui s'y trouvait : une image, un fichier, un morceau de texte copié. Laissez cette option activée si vous copiez souvent des choses et ne voulez pas les perdre.</td></tr>" +
			"<tr><td>Saisie caractère par caractère</td><td>Au lieu de coller le texte d'un bloc, l'application le tape comme si vous le saisissiez vous-même. C'est plus lent, mais cela dépanne là où le collage depuis le presse-papiers est interdit : certains formulaires bancaires, des terminaux, de vieux programmes.</td></tr>" +
			"<tr><td>Délai avant l'insertion</td><td>Une courte pause avant de remettre le texte à la fenêtre. Rarement utile : il arrive qu'un programme n'ait pas le temps de recevoir le texte, et le début de la phrase se perd.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Bandeau à l'écran</p>" +
			"<p>C'est ici que vous décidez s'il faut afficher le bandeau, et où exactement.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Afficher le bandeau</td><td>Désactivez-le s'il vous gêne ou si les signaux sonores vous suffisent.</td></tr>" +
			"<tr><td>Où afficher le bandeau</td><td>Un schéma de l'écran avec neuf emplacements : cliquez sur le coin où le bandeau ne gênera pas.</td></tr>" +
			"<tr><td>Au curseur</td><td>Le bandeau apparaît près de l'endroit où vous dictez. Si le programme n'indique pas où se trouve le curseur, il apparaît près du pointeur de la souris.</td></tr>" +
			"<tr><td>Place à vous</td><td>Vous pouvez simplement faire glisser le bandeau à la souris, et il retient l'emplacement.</td></tr>" +
			"<tr><td>Écran</td><td>Sur quel moniteur l'afficher, si vous en avez plusieurs.</td></tr>" +
			"<tr><td>Afficher le texte reconnu</td><td>Après l'insertion, le bandeau montre la phrase elle-même plutôt que le nombre de caractères. Pratique pour vérifier, mais toute personne qui regarde votre écran verra aussi la phrase.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-models\">L'onglet « Langues »</p>" +
			"<p>Ici, vous dites dans quelle langue vous allez dicter, et l'application décide avec quoi la reconnaître. Il y a plusieurs modèles : certains sont rapides, d'autres précis, d'autres encore connaissent des langues rares.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Langue de la parole</td><td>La langue dans laquelle vous parlez. Si vous en parlez plusieurs, choisissez « Auto » : le modèle s'y retrouve tout seul, un peu plus lentement et un peu moins précisément toutefois que lorsque la langue est nommée explicitement.</td></tr>" +
			"<tr><td>Quel modèle pour quelle langue</td><td>Cliquez sur une langue : la liste des modèles installés qui la connaissent se déplie, avec une note de vitesse et de précision et la mémoire qu'ils demandent. Si le modèle recommandé n'est pas encore téléchargé, il vient en dernier : activez-le, et l'application propose de le télécharger. Les autres modèles se téléchargent dans l'onglet « Modèles ». Ainsi, une langue peut garder un modèle rapide pendant qu'une autre en reçoit un précis. La ligne « Auto », à part, est commune : son modèle sert toutes les langues qui n'ont pas le leur, et celles-ci apparaissent en gris dans la liste. C'est aussi ce modèle qui reconnaît la langue parlée quand aucune langue de la parole n'est définie.</td></tr>" +
			"<tr><td>Raccourci propre</td><td>Dans une langue dépliée, il y a une place pour sa propre combinaison de touches. Maintenez-la, et la dictée se fait dans cette langue avec son modèle, ses remplacements et ses règles, quelle que soit la langue de la parole réglée ; le raccourci principal garde la langue choisie plus haut. C’est ainsi que l’on dicte l’anglais avec une combinaison et sa propre langue avec une autre, sans ouvrir les réglages. Pendant l’enregistrement, le bandeau affiche le code de la langue. Une combinaison ne peut pas répéter la principale ni celle d’une autre langue.</td></tr>" +
			"</table>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Russe<span class=\"hs\">GigaAM v3 · précision 5 sur 5 · vitesse 5 sur 5 · 232 Mo</span></label><span class=\"hchip\"><i></i>active</span></div>" +
			"<div class=\"hrow\"><label>Anglais<span class=\"hs\">comme la détection automatique · Nemotron 3.5</span></label><button class=\"hbtn\">Choisir</button></div>" +
			"<div class=\"hcap\">on voit quel modèle s'occupe d'une langue et ce qu'il coûte en vitesse et en place sur le disque</div>" +
			"</div>" +
			"<p class=\"hsub\">Traduction</p>" +
			"<p>Certains modèles savent faire plus que transcrire la parole : ils la traduisent aussitôt. Vous parlez une langue, et le texte arrive dans le champ dans une autre. C'est Whisper qui traduit : vers l'anglais avec sa fonction de traduction intégrée, vers les autres langues en lui indiquant la langue de sortie comme langue de la parole ; pour les paires de langues éloignées, la qualité est inégale. Si le modèle choisi ne sait pas traduire, une ligne orange apparaît à côté de l'interrupteur : si Whisper est installé, le bandeau propose de traduire avec lui, sinon le texte reste dans la langue source.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Changer la langue de sortie du texte</td><td>Active la traduction.</td></tr>" +
			"<tr><td>Langue de sortie du texte par défaut</td><td>La langue vers laquelle traduire si vous n'en avez pas choisi une autre pendant la dictée elle-même.</td></tr>" +
			"<tr><td>Demander la langue de sortie du texte</td><td>Vous pouvez ne pas demander et toujours traduire vers la langue par défaut. Vous pouvez demander à chaque fois : après la dictée, des boutons de langues apparaissent sur le bandeau. Ou demander avec délai : les mêmes boutons, mais si vous n'avez pas appuyé à temps, c'est la langue par défaut qui est prise. La ligne « Délai, s » est le nombre de secondes pendant lesquelles le bandeau attend un choix avant de prendre la langue par défaut.</td></tr>" +
			"<tr><td>Langues du dialogue</td><td>Quelles langues proposer sous forme de ces boutons. Gardez-en deux ou trois que vous utilisez vraiment, sinon choisir prendra plus de temps que parler.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-rules\">L'onglet « Règles »</p>" +
			"<p>Trois listes qui corrigent le texte automatiquement, avant même qu'il n'atteigne la fenêtre. Toutes trois sont facultatives : l'application fonctionne très bien sans elles.</p>" +
			"<p class=\"hsub\">Ponctuation et majuscules</p>" +
			"<p>D'où viennent les points, les virgules et les majuscules du texte. Il y a trois options : <b>du modèle</b> (le modèle les place comme il les a entendus ; rapide et en général suffisant), <b>par le modèle d'édition</b> (un deuxième modèle ajoute les signes ; plus soigné, mais chaque dictée prend quelques secondes de plus) et <b>retirer</b> (le texte sort d'un seul tenant, sans signes ; rarement utile, par exemple pour une barre de recherche).</p>" +
			"<p class=\"hsub\">Dictionnaire</p>" +
			"<p>Une liste de mots que le modèle ne connaît généralement pas : noms de famille, noms d'entreprises, termes professionnels. Ce n'est pas un ordre « écris comme ça », mais un indice : quand il entend quelque chose de proche, le modèle choisit plus volontiers votre variante.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hchips\"><span class=\"hchip\">GitHub</span><span class=\"hchip\">Docker</span><span class=\"hchip\">Kubernetes</span><span class=\"hchip\">HoldToType</span></div>" +
			"<div class=\"hcap\">les mots s'ajoutent un par un et vivent sur des cartes séparées</div>" +
			"</div>" +
			"<p class=\"hdim\">Seuls les modèles Whisper lisent le dictionnaire. Nemotron, Parakeet, GigaAM et les autres modèles n'acceptent aucun indice : pour eux, l'outil, c'est la liste des remplacements plus bas. Le jeu de mots par défaut suit la langue tant que vous n'écrivez pas le vôtre.</p>" +
			"<p class=\"hsub\">Remplacements après la reconnaissance</p>" +
			"<p>C'est aussi une liste de mots, mais elle fonctionne autrement : ce n'est plus un indice, c'est une garantie. Ce qui apparaît à gauche devient ce qui est à droite. Chaque remplacement a trois réglages : <b>Mots entiers uniquement</b> (alors « chat » ne touchera pas à « château », et c'est en général ce qu'on veut), <b>Respecter la casse</b> (alors « Pierre » et « pierre » comptent comme des mots différents) et <b>Langue de la règle</b> (le remplacement ne s'applique que lorsque vous dictez dans cette langue).</p>" +
			"<p class=\"hsub\">Commandes vocales</p>" +
			"<p>Des phrases qui n'arrivent pas dans le texte mais déclenchent une action. Le saut de ligne, le nouveau paragraphe et votre propre texte sont reconnus en mots entiers à n'importe quel endroit de la phrase. L'annulation et les commandes de mise en forme n'agissent qu'à la fin de la dictée, l'effacement seulement s'il est dit seul. Une commande de mise en forme dite seule s'applique à la dictée suivante, et le bandeau affiche « Phrase suivante : … ».</p>" +
			"<ul>" +
			"<li><b>« nouvelle ligne »</b> : passer à la ligne ;</li>" +
			"<li><b>« nouveau paragraphe »</b> : laisser une ligne vide entre les paragraphes ;</li>" +
			"<li><b>« annuler »</b> : jeter la phrase et ne rien insérer ;</li>" +
			"<li><b>« efface ça »</b> : effacer ce que le programme a inséré en dernier ;</li>" +
			"<li><b>« en titre »</b> : placer un signe devant la phrase, # par défaut, et une ligne vide après ;</li>" +
			"<li><b>« en liste »</b> : couper la phrase aux virgules, aux points-virgules et au mot « et » en lignes qui commencent par un tiret ;</li>" +
			"<li><b>« avec majuscule »</b> : commencer la phrase par une majuscule ;</li>" +
			"<li><b>« entre guillemets »</b> : mettre la phrase entre guillemets ;</li>" +
			"<li><b>« sans point »</b> : retirer le point final ;</li>" +
			"<li><b>votre propre commande</b> : insérer un texte tout prêt, comme une signature, une adresse ou une réponse type.</li>" +
			"</ul>" +
			"<p>L'effacement ne retire que ce que le programme lui-même a inséré en dernier, et seulement si rien n'a été tapé ni cliqué depuis, que la fenêtre est la même, que le texte n'avait pas de sauts de ligne, qu'il n'a pas été envoyé avec Entrée et qu'il date de moins de cinq minutes. Le texte déjà présent dans la fenêtre n'est jamais touché.</p>" +
			"<p class=\"hdim\">Le bouton « Ajouter un mot » ouvre un champ où l’on peut écrire plusieurs mots à la fois, séparés par des virgules ; les mots déjà présents dans le dictionnaire sont ignorés. « Ajouter un remplacement » ouvre une fenêtre où l’on écrit ce qui est entendu et ce qu’il faut obtenir, et où l’on choisit les trois interrupteurs. « Ajouter une commande » ouvre une fenêtre avec la phrase, une action à choisir dans une liste et, pour une commande personnelle, le texte qu’elle insère.</p>" +
			"<p class=\"wh\" id=\"s-post\">L'onglet « Post-traitement »</p>" +
			"<p>Le post-traitement, c'est un deuxième modèle qui réécrit le texte reconnu selon votre consigne. Par exemple : « retire les mots parasites et les répétitions », « fais-en un e-mail professionnel », « présente ça sous forme de liste ». La consigne s'écrit avec des mots ordinaires et s'appelle un prompt.</p>" +
			"<p>Par défaut, il est désactivé, et voici pourquoi : c'est la seule étape qui ralentit nettement la dictée. Au lieu d'une ou deux secondes, l'insertion en prend plusieurs, et sur une machine modeste jusqu'à une dizaine.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Activer le post-traitement</td><td>L'interrupteur principal. Tant qu'il est désactivé, le reste de l'onglet ne fonctionne pas, et le texte est inséré tel qu'il a été reconnu.</td></tr>" +
			"<tr><td>Modèle · Locale</td><td>Un éditeur qui tourne sur votre ordinateur. Rien n'en sort, mais il faut de la mémoire : ces modèles pèsent un gigaoctet ou plus. Le modèle se choisit dans la liste des modèles installés ; on en trouve et télécharge un autre, ou on supprime celui qui ne sert plus, dans l'onglet « Modèles ».</td></tr>" +
			"<tr><td>Modèle · Serveur externe</td><td>Au lieu de votre propre modèle, le texte est envoyé à un service extérieur : OpenAI, Groq ou votre propre serveur. Plus rapide et plus intelligent, mais le texte quitte votre ordinateur. La clé d'accès est stockée chiffrée, et le bouton « Tester la connexion » vérifie que l'adresse et la clé fonctionnent. Le bouton « Configurer » ouvre une fenêtre avec l’adresse, le modèle et la clé, et « Effacer » les efface.</td></tr>" +
			"<tr><td>Prompts</td><td>Vos consignes pour l'éditeur. Les prompts cochés s'appliquent l'un après l'autre, de haut en bas : d'abord, disons, le nettoyage, puis le style professionnel. Si rien n'est coché, le post-traitement ne fait rien, et l'application vous en avertit par une ligne jaune. Le bouton « Ajouter » ouvre une fenêtre où l’on écrit le nom d’un nouveau prompt et son texte.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">La voix ne part jamais vers un serveur externe, seulement le texte reconnu. Mais ce texte, lui, part bel et bien : activez donc cette option en connaissance de cause.</div>" +
			"<p>Chaque prompt a un <b>nom</b> (c'est sous ce nom qu'il apparaît sur le bandeau pendant qu'il travaille), un <b>texte de consigne</b> en mots ordinaires, un <b>raccourci propre</b> facultatif (dicter avec ce raccourci fait passer la phrase par ce seul prompt, sans les autres) et un <b>test</b> : un champ où vous pouvez taper une phrase et voir ce qui en sort, sans rien dicter.</p>" +
			"<p class=\"wh\" id=\"s-subs\">L'onglet « Sous-titres, traduction »</p>" +
			"<p>Les sous-titres notent ce que joue l'ordinateur – un appel, une vidéo, un cours – et affichent les mots dans une petite fenêtre qui reste au-dessus des autres. C'est la même reconnaissance que pour la dictée, sauf que le son vient des haut-parleurs et non du micro, et la dictée continue de fonctionner pendant les sous-titres. Les sons de l'application elle-même ne sont pas notés.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"lays\"><div class=\"srccard lay on\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"188.50\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"91.83\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"2.92\" y=\"38.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"116.50\" y=\"36.50\" width=\"18\" height=\"4\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick on\"></span>sur deux lignes</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"107.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"77.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"97.99\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"51.30\" width=\"58.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"130.67\" y=\"19.87\" width=\"92.53\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"30.35\" width=\"108.72\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"40.83\" width=\"69.40\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"51.30\" width=\"83.28\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"126.00\" y=\"15.00\" width=\"1.00\" height=\"42.08\" style=\"fill:var(--line)\"/><rect x=\"124.50\" y=\"28.59\" width=\"4\" height=\"18\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>sur deux colonnes</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"30.35\" width=\"174.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"40.83\" width=\"203.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>traduction seule</span></div></div>" +
			"<div class=\"hcap\">la fenêtre des sous-titres avec traduction : sur deux lignes, sur deux colonnes et traduction seule</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Démarrer les sous-titres</td><td>Les démarre et les arrête. La ligne à côté dit ce qui se passe : arrêtés, chargement du modèle, à l'écoute ou redémarrage de la reconnaissance. Le menu de la zone de notification, un raccourci à eux et la croix de la fenêtre font de même.</td></tr>" +
			"<tr><td>Raccourci clavier</td><td>Démarre et arrête les sous-titres depuis n'importe quelle fenêtre. Il ne lance jamais de dictée et ne peut pas reprendre un autre raccourci.</td></tr>" +
			"<tr><td>Ce que les sous-titres écoutent</td><td>« Tout le son de l'ordinateur » — les sous-titres entendent tout ce que joue l'ordinateur, comme avant. « Programmes choisis » — seulement les programmes que vous activez dans la liste « Programmes avec du son », par exemple un appel sans musique ni notifications. La liste montre les programmes qui ont du son maintenant et ceux choisis plus tôt, même s'ils ne sont pas lancés ; chacun a son icône, son état — « joue du son », « silencieux » ou « pas lancé » — et une barre de niveau : vive pour ceux qui sont activés, terne pour ceux qui jouent du son sans être entendus par les sous-titres. Plusieurs programmes peuvent être activés à la fois, et « Actualiser » relit la liste. Un programme est choisi en entier, avec tous ses processus : un seul onglet du navigateur ne peut donc pas être isolé. Un programme lancé depuis l'un des programmes choisis peut être entendu en même temps que lui : Windows fournit le son d'un programme en même temps que celui des programmes qu'il a lancés. Si aucun des programmes activés ne joue de son et que le micro est coupé, les sous-titres attendent et le disent au lieu de passer d'eux-mêmes à tout le son ; les programmes qui commencent ou cessent de jouer sont pris en compte sans redémarrage. Si Windows ne sait pas fournir le son d'un seul programme, cette carte n'est pas disponible et les sous-titres écoutent tout le son.</td></tr>" +
			"<tr><td>Entendre aussi mon micro</td><td>Ajoute au son choisi le micro choisi pour la dictée ; la dictée elle-même fonctionne comme d'habitude. Votre parole va là où vont les autres sous-titres : dans la fenêtre des sous-titres, dans la traduction — y compris vers un serveur de traduction externe s'il est choisi — et dans la transcription si elle est enregistrée. Utilisez un casque, sinon le micro entendra vos interlocuteurs une seconde fois. Si le micro ne s'ouvre pas, les sous-titres continuent sans lui et le journal dit pourquoi. Tant que le micro est entendu, les sous-titres n'attendent pas les programmes silencieux : la ligne sous leur titre dit qu'ils écoutent le micro et que les programmes choisis se taisent pour l'instant.</td></tr>" +
			"<tr><td>Langue parlée</td><td>La langue de ce que vous écoutez, distincte de la langue de dictée. Le modèle est celui que l'onglet « Langues » donne à cette langue. Un modèle en streaming écrit les mots au fil de la parole, les autres chaque phrase une fois celle-ci terminée. Un modèle Whisper a besoin de nombreuses secondes par phrase sur un processeur, son texte a donc un net retard sur la parole ; les phrases accumulées lui sont envoyées ensemble et ressortent en une seule ligne. Si le modèle de cette langue n’est pas installé ou prendrait beaucoup de retard, un bouton « Ouvrir « Langues » » apparaît à côté.</td></tr>" +
			"<tr><td>Traduction</td><td>L'interrupteur du titre active la traduction, « Langue de traduction » choisit la langue. Avec la traduction, la fenêtre a deux parties : en haut, d'une couleur plus pâle, ce qui a été dit, en bas la traduction ; la limite entre les deux se tire à la souris, et « Lignes de texte » compte alors pour chaque partie. Le titre de la fenêtre indique « Traduction » et les langues, par exemple EN → RU. La parole est découpée en phrases au fil de l'écoute, et chaque phrase part aussitôt à la traduction ; le traducteur reçoit avec elle les phrases précédentes, si bien qu'une phrase coupée en morceaux est traduite d'un seul tenant. Une phrase qui n'a pas pu être traduite s'affiche telle qu'elle a été entendue. Si la traduction est activée mais que rien ne peut traduire, une ligne sous le titre « Traduction » dit pourquoi — c'est le seul endroit de l'onglet qui signale que la fenêtre affiche le texte sans traduction. La traduction est enregistrée dans un fichier à part, à côté de la transcription. Le traducteur se choisit dans le bloc « Traducteur » en dessous, avec l'une des trois cartes ; le programme ne le change jamais de lui-même.</td></tr>" +
			"<tr><td>Traduire des phrases entières</td><td>Coupe la parole pour la traduction non plus aux pauses, mais à la fin des phrases : un petit modèle de ponctuation sur le processeur repère d'après le sens où finit la phrase, et le traducteur la reçoit en entier ; la traduction arrive donc un peu plus tard. Si une phrase dure plus de huit secondes, le traducteur « Haute qualité » et le serveur externe affichent d'abord un brouillon de traduction de ce qui a été dit, puis, quand la phrase se termine, la traduction de la phrase entière le remplace ; seule celle-ci va dans la transcription. Il faut pour cela le modèle Horizon Punctuation Small, 289 Mo. Tant qu'il manque, la ligne indique « Aucun modèle pour cela pour l'instant. » avec un bouton qui télécharge le modèle et active ensuite le réglage tout seul ; pendant le téléchargement, on voit le pourcentage et une croix qui l'annule. Le modèle se supprime dans l'onglet « Modèles ». Sans le modèle, ou s'il ne répond plus, la parole est coupée aux pauses comme avant.</td></tr>" +
			"<tr><td>Haute qualité</td><td>Un modèle de traduction sur la carte graphique : il traduit le mieux, phrase par phrase, un instant après la parole. Le traducteur trouve lui-même le sujet de la conversation et ses termes, d'après ce qui a déjà été dit, et garde les mêmes termes pendant toute la conversation. En dessous, la carte montre les modèles de traduction téléchargés, sous forme des mêmes cartes que les modèles de l'onglet « Langues » : le nom, les barres de précision et de vitesse, la mémoire de carte graphique nécessaire et la place sur le disque. Celui dont l'interrupteur est activé traduit ; pour changer de modèle, activez-en un autre. Nous recommandons Gemma 4 E4B : il est plus précis avec les termes. Un modèle qui ne tient pas dans la carte graphique ou qui se télécharge encore ne peut pas être choisi : sa carte dit pourquoi ou montre le pourcentage et une croix qui annule le téléchargement. Votre propre fichier .gguf du dossier models figure aussi dans la liste, mais il n'est pas vérifié et la traduction risque de ne pas marcher. Les autres modèles se téléchargent et se suppriment dans l'onglet « Modèles » ; la plaque sous la liste y mène. Tant qu'il n'y a aucun modèle, la carte propose de télécharger le modèle recommandé ; s'il ne tient pas dans votre carte graphique, elle dit pourquoi au lieu de le proposer. Le modèle est chargé sur la carte graphique quand les sous-titres démarrent et la quitte quand ils s'arrêtent ; si vous changez de modèle pendant les sous-titres, le nouveau est chargé et les phrases l'attendent.</td></tr>" +
			"<tr><td>Rapide</td><td>Un moteur de traduction léger sur le processeur : une phrase prend quelques centièmes de seconde, et la traduction est plus littérale que celle du modèle. Il lui faut des packs de langue d'environ 35 Mo chacun. La ligne « packs de langue » montre les paires ajoutées, par exemple English → Русский ; « Ajouter un pack » ouvre la liste des paires vers la langue de traduction actuelle avec la taille qui reste à télécharger, et un clic sur une paire lance le téléchargement. Les packs n'existent que depuis et vers l'anglais, les autres paires se traduisent donc en deux étapes, par l'anglais, et demandent les deux packs ; un pack commun ne se télécharge qu'une fois. La croix à côté d'une paire annule le téléchargement ou, au second clic, retire la paire avec les packs dont aucune autre paire n'a besoin. Quand la langue parlée est détectée automatiquement, elle est reconnue aux premiers mots, et la parole qui a un pack est traduite.</td></tr>" +
			"<tr><td>Serveur externe</td><td>Le même serveur que dans l'onglet « Post-traitement » : OpenAI, Groq, votre vLLM — tout ce qui a une API compatible. Il se configure et se teste dans cette carte comme là-bas, et un changement à un endroit se voit à l'autre ; le configurer ici ne l'active pas pour le post-traitement. Chaque phrase terminée des sous-titres est envoyée à ce serveur ; le son ne part jamais. Les boutons « Tester la connexion », « Effacer » et « Configurer » fonctionnent comme dans l’onglet « Post-traitement ».</td></tr>" +
			"<tr><td>Fenêtre des sous-titres</td><td>Où elle se trouve, quelle taille elle a et quelle taille ont les lettres. « Disposition » place les deux parties d'une fenêtre avec traduction l'une au-dessus de l'autre — « sur deux lignes » — ou côte à côte, « sur deux colonnes » : à gauche ce qui est entendu, à droite la traduction ; la limite entre les colonnes se déplace aussi à la souris, et chaque colonne prend toute la hauteur de la fenêtre, elle a donc deux fois plus de lignes. Sans traduction, les cartes ne changent rien. La troisième carte, « traduction seule », masque ce qui est entendu : la fenêtre ne se partage pas et n'affiche que la traduction, et la transcription s'écrit comme avant. « Taille du texte » se choisit avec l'une de trois tuiles de lettres ; la taille choisie est écrite à côté. L'emplacement se choisit sur l'image d'un écran, comme pour le bandeau de dictée : un clic sur l'une des neuf places y met la fenêtre, et avec « Place à vous » elle peut aller n'importe où, en tirant la marque sur l'image ou la fenêtre elle-même ; avec plusieurs moniteurs, on choisit l'écran. La taille se change à la souris par les bords et les coins ; la hauteur se cale sur un nombre entier de lignes, et la largeur et les lignes sont retenues pour chaque résolution d'écran. « Lignes de texte » s'applique là où aucune taille n'est encore fixée, et « Rétablir la taille » oublie celles qui le sont. La molette au-dessus de la fenêtre fait défiler le texte vers l'arrière de trois lignes par cran ; pendant que vous lisez l'ancien, le nouveau texte ne le déplace pas, et la marque « au plus récent ↓ » dans le titre ramène à la parole en cours. Dans l’onglet, ce sont les lignes : « Taille de la fenêtre » pour la taille et sa remise à zéro, « Place à vous » pour une place n’importe où, « Où afficher la fenêtre » pour la place sur l’image de l’écran, « Écran » pour le moniteur.</td></tr>" +
			"<tr><td>Enregistrer la transcription</td><td>Chaque session écrit un fichier texte dans le dossier transcripts à côté du programme : une première ligne avec la date, la langue et le modèle, puis chaque ligne terminée avec l'heure à laquelle elle a commencé. Rien n'est écrit tant que la première ligne n'est pas terminée. Quand la traduction est activée, le nom de la transcription porte original et le code de la langue parlée, et un second fichier apparaît à côté, avec translation et le code de la langue cible, par exemple 2026-11-12_10-18-29_original_EN.txt et 2026-11-12_10-18-29_translation_RU.txt. La ligne « Dossier des transcriptions » montre où ils se trouvent, et le bouton « Ouvrir le dossier » ouvre ce dossier.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Vos interlocuteurs doivent savoir que leurs paroles sont transcrites.</div>" +
			"<p class=\"wh\" id=\"s-meet\">L'onglet « Résumés »</p>" +
			"<p>Une réunion est une conversation que les sous-titres ont enregistrée dans un fichier : un appel, un cours ou une vidéo de plus d'une minute. L'onglet les montre toutes, les plus récentes d'abord, et la recherche en tête de liste regarde non seulement dans les résumés mais aussi dans les conversations. Cliquez sur une carte et la réunion s'ouvre ; la flèche à gauche de son nom, Échap ou un clic sur « Résumés » dans le menu ramènent à la liste.</p>" +
			"<p>Chaque réunion peut recevoir un résumé : ce qui a été discuté, ce qui a été décidé et ce qu'il faut faire. Ses réglages se trouvent sous la liste, dans le bloc « Résumé ».</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Rédiger le résumé</td><td>Le bouton sur la carte d'une réunion et à l'intérieur. Si le modèle n'est pas encore là, l'application demande s'il faut le télécharger et rédige le résumé quand le modèle est prêt. Plusieurs réunions se mettent en file, et la croix à côté de la progression arrête le travail.</td></tr>" +
			"<tr><td>Rédiger le résumé juste après la réunion</td><td>Quand vous arrêtez les sous-titres, le résumé se rédige tout seul si la conversation a duré plus de cinq minutes. Désactivé tant que vous ne l'activez pas.</td></tr>" +
			"<tr><td>Langue du résumé</td><td>La langue de rédaction, quelle que soit la langue parlée. Les résumés déjà prêts ne changent pas.</td></tr>" +
			"<tr><td>En bref · Décidé · À faire · Questions ouvertes · Ce dont on a parlé</td><td>Les parties du résumé ; les parties vides sont omises. À gauche d'un point se trouve l'heure à laquelle on en a parlé : cliquez sur le point et la conversation s'ouvre à cet endroit.</td></tr>" +
			"<tr><td>Conversation</td><td>Tout le texte de la réunion avec les heures. Si les sous-titres ont été traduits, un sélecteur montre la traduction ou l'original. La flèche à côté, c'est « Ouvrir le fichier de transcription ».</td></tr>" +
			"<tr><td>Copier</td><td>Met le résumé en texte dans le presse-papiers, pour le coller dans un courriel ou une discussion.</td></tr>" +
			"<tr><td>Rédiger à nouveau</td><td>Rédige le résumé encore une fois et remplace l'ancien.</td></tr>" +
			"<tr><td>Supprimer la réunion</td><td>Place la transcription, la traduction et le résumé dans la Corbeille de Windows. Une clé USB ou un lecteur réseau n'a pas de Corbeille : les fichiers y sont supprimés définitivement, et la question le précise.</td></tr>" +
			"</table>" +
			"<p>Un résumé peut se tromper : le modèle confond qui a proposé quoi et ce qui a été décidé à la fin. C'est pourquoi les points portent une heure — vérifiez l'important dans la conversation. L'application ne sait pas qui parle : une tâche n'a de responsable que si un nom a été dit à voix haute.</p>" +
			"<p>Le résumé est rédigé par le modèle Gemma 4 E4B sur votre carte graphique et demande 4 Go de sa mémoire. Sans une telle carte, les réunions s'ouvrent, se cherchent et se suppriment quand même, mais sans résumés. Si votre serveur traduit les sous-titres, c'est lui qui rédige le résumé : aucune carte graphique n'est nécessaire, mais le texte de la conversation lui est envoyé. Les sous-titres passent d'abord : tant qu'ils ont besoin de la carte graphique, le résumé attend, et un résumé commencé cède la place puis est rédigé depuis le début.</p>" +
			"<p>Le résumé terminé est un fichier texte dans le dossier transcripts à côté de la transcription, avec le mot summary dans son nom.</p>" +
			"<p class=\"wh\" id=\"s-stats\">L'onglet « Statistiques »</p>" +
			"<p>Combien vous avez dicté et combien de temps cela vous a fait gagner. Le programme ne garde que des nombres par jour : dictées, mots, secondes de parole, langues, programmes, modèles et durée des sous-titres ; le texte des dictées n'est pas ici. Les statistiques sont toujours tenues, même quand l'historique est désactivé. Les mots dictés dans les programmes de la liste « Ne jamais enregistrer depuis ces programmes » de l'onglet « Historique » sont comptés, mais vont dans « Autres » et non sous le nom du programme.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Bilan</td><td>La période se choisit avec les boutons « Semaine », « Mois », « Trimestre », « Semestre » et « Année » — les 7, 30, 90, 180 et 365 derniers jours jusqu'à aujourd'hui —, « Depuis le début » et « Période personnalisée » ; ses dates sont écrites à côté. Une période personnalisée ajoute les champs « du » et « au » : un clic ouvre un calendrier, on peut choisir n'importe quel jour du premier jour des statistiques à aujourd'hui, et si le début tombe après la fin, le programme les inverse. Le choix est commun avec la carte de l'onglet « État » et il est retenu. Trois nombres : combien de dictées, combien de mots elles contenaient et combien de minutes vous avez parlé. « Temps gagné », c'est le temps qu'il faudrait pour taper ces mots moins le temps de parole, en minutes entières ; la ligne à côté montre les deux parties.</td></tr>" +
			"<tr><td>Si vous tapez</td><td>Votre vitesse de frappe, de 10 à 150 mots par minute, 40 par défaut. Elle ne change que « Temps gagné » sur cet onglet et sur « État ». Si la frappe ne prend pas plus de temps que la parole, le gain est 0 et la ligne le dit.</td></tr>" +
			"<tr><td>Par jour</td><td>Des barres de mots sur la période : jusqu'à 31 jours, par jour ; jusqu'à six mois, par semaine du lundi au dimanche ; au-delà et depuis le début, par mois ; le titre du bloc dit ce que montrent les barres. Le jour, la semaine ou le mois en cours est mis en évidence. Pointez une barre pour voir ses dates et son nombre.</td></tr>" +
			"<tr><td>Langues</td><td>Dans quelles langues vous avez dicté : la part des mots et leur nombre. Quand la langue est détectée automatiquement, le programme la reconnaît aux mots de la dictée elle-même et, s'il n'y arrive pas, écrit « Auto ».</td></tr>" +
			"<tr><td>Programmes</td><td>Où le texte est allé : les cinq programmes avec la plus grande part de mots, sous le nom que le programme se donne, par exemple Google Chrome, et le reste sur une ligne « Autres ».</td></tr>" +
			"<tr><td>Vitesse</td><td>Combien de temps il faut en moyenne entre le relâchement des touches et l'insertion du texte, pour chaque modèle de reconnaissance séparément, et combien de dictées il a reconnues.</td></tr>" +
			"<tr><td>Sous-titres</td><td>Combien de temps les sous-titres ont écouté le son et quelle part a été traduite, et en dessous la traduction par paire de langues. Le bloc apparaît quand des sous-titres ont tourné pendant la période.</td></tr>" +
			"<tr><td>Réinitialiser les statistiques</td><td>Efface tous les nombres de tous les jours. Le programme demande d'abord confirmation.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\">Avant la première dictée, l'onglet montre ce qui apparaîtra ici et le raccourci pour dicter.</p>" +
			"<p class=\"wh\" id=\"s-about\">« À propos » et « Contacts »</p>" +
			"<p>L'onglet « À propos » contient un court texte sur ce qu'est l'application et comment elle est construite, ainsi que la liste de toutes les bibliothèques tierces dont elle est faite, avec leurs licences. Les noms sont cliquables et mènent aux pages de ces projets. On y trouve aussi un lien vers le dépôt, où se trouvent le code source et toutes les versions.</p>" +
			"<p>« Contacts » propose trois cartes : l'e-mail, le dépôt et une page pour les bugs et les idées. Chacune dit à quoi elle sert et donne l'adresse, que vous pouvez sélectionner et copier. En bas, un seul bouton : « Écrire » ouvre votre logiciel de messagerie avec le destinataire déjà rempli, « Ouvrir » ouvre le dépôt dans le navigateur, « Signaler » la page des bugs et des idées. L'icône à côté de l'adresse e-mail la copie.</p>" +
			"<p class=\"wh\" id=\"s-files\">Ce qu'il y a dans le dossier de l'application</p>" +
			"<p>L'application est portable : tout ce qui lui appartient se trouve dans un seul dossier et ne se répand nulle part ailleurs.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>config.json</td><td>Tous vos réglages dans un seul fichier texte. Vous pouvez le copier sur un autre ordinateur pour ne pas tout reconfigurer.</td></tr>" +
			"<tr><td>holdtotype.log</td><td>Le journal. Le premier endroit où regarder si l'application se comporte bizarrement.</td></tr>" +
			"<tr><td>holdtotype-history.json</td><td>L'historique des dictées, si vous l'avez activé. Du texte ordinaire : si vous le souhaitez, vous pouvez simplement supprimer le fichier.</td></tr>" +
			"<tr><td>holdtotype-stats.json</td><td>Statistiques : des nombres par jour, sans texte ; supprimez le fichier pour repartir de zéro.</td></tr>" +
			"<tr><td>models</td><td>Le dossier des modèles téléchargés, la partie la plus lourde avec plusieurs gigaoctets : modèles de reconnaissance, modèles éditeurs, modèle de traduction des sous-titres, et dans models/fast les packs de langue du traducteur « Rapide ». Lui aussi peut être emporté sur un autre ordinateur pour ne rien retélécharger.</td></tr>" +
			"<tr><td>transcripts</td><td>Les transcriptions des sous-titres, un fichier texte par session, leurs traductions quand la traduction est activée, et les résumés des réunions, avec le mot summary dans le nom. Ce sont vos documents : le désinstallateur ne les supprime que si vous lui demandez aussi d'effacer les réglages et les données.</td></tr>" +
			"<tr><td>whisper-server, sherpa-server, llama-server, fast-translator</td><td>Les petits programmes qui font tourner les modèles : whisper-server et sherpa-server avec sherpa-online-server pour la reconnaissance, llama-server pour le modèle éditeur, llama-server-gpu pour le modèle de traduction sur la carte graphique, fast-translator pour le traducteur « Rapide ». Sans eux, un modèle n’est qu’un fichier que rien ne sait lire.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-privacy\">Ce qui part sur internet et ce qui n'y part pas</p>" +
			"<ul>" +
			"<li><b>La voix</b> n'est ni enregistrée ni envoyée, sauf si vous avez vous-même activé la reconnaissance sur un autre ordinateur.</li>" +
			"<li><b>Les sous-titres</b> sont reconnus ici, comme la dictée, et la transcription reste dans le dossier transcripts ; avec la reconnaissance sur un autre ordinateur, les phrases partent vers ce serveur ; avec la traduction par le serveur externe, chaque phrase terminée part vers lui.</li>" +
			"<li><b>Le texte</b> ne quitte pas la machine, sauf si vous avez vous-même activé un serveur externe de post-traitement.</li>" +
			"<li><b>L'historique</b> est un fichier à côté de l'application et se vide selon la durée que vous avez choisie.</li>" +
			"<li><b>Le réseau</b> sert à télécharger un modèle, le modèle de traduction ou un pack de langue, à chercher des modèles sur Hugging Face et à vérifier les mises à jour. Cette vérification peut être coupée.</li>" +
			"<li><b>La clé</b> d'un service externe est stockée chiffrée par Windows et n'apparaît jamais dans le journal.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-trouble\">Si quelque chose ne va pas</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Le texte n'apparaît pas dans le champ</td><td>Le programme n'accepte pas le collage depuis le presse-papiers. Activez « Saisie caractère par caractère » dans l'onglet « Commandes et comportement », ou ajoutez un petit délai avant l'insertion.</td></tr>" +
			"<tr><td>La dictée ne démarre pas</td><td>Le raccourci clavier est pris par un autre programme. Choisissez-en un autre, de préférence avec la touche Windows : ces combinaisons sont plus rarement prises.</td></tr>" +
			"<tr><td>Seul du silence a été enregistré</td><td>Ce n'est pas le bon microphone, ou il est coupé. Ouvrez l'onglet « Microphone », regardez la barre de niveau et appuyez sur « Vérifier le microphone ».</td></tr>" +
			"<tr><td>La première dictée est arrivée plus tard que d’habitude</td><td>Le modèle est chargé en mémoire à la première utilisation après le démarrage, et de nouveau après un déchargement : par le bouton « Décharger », par l’icône de la ligne du modèle ou par le réglage « Décharger les modèles en cas d'inactivité ». L’enregistrement démarre quand même tout de suite, et le texte apparaît dès que le modèle est chargé. Si le délai vous gêne, réglez « Décharger les modèles en cas d'inactivité » dans l’onglet « Modèles » sur « ne pas décharger ».</td></tr>" +
			"<tr><td>Le modèle n’est pas installé</td><td>« État » et la ligne en bas de la fenêtre disent pour quelle langue le modèle manque. Téléchargez-le dans l’onglet « Modèles » ou choisissez un autre modèle installé pour cette langue dans l’onglet « Langues ».</td></tr>" +
			"<tr><td>Les sous-titres ne sont pas traduits</td><td>Sous le titre « Traduction » de l’onglet « Sous-titres, traduction », une ligne dit pourquoi : le modèle de traduction ou un pack de langue n’est pas téléchargé ou se télécharge encore, le serveur externe n’est pas configuré, ou la langue de traduction est celle de la parole elle-même. Téléchargez ce qui manque, configurez le serveur ou choisissez un autre traducteur ; le programme ne change jamais de traducteur tout seul. N’oubliez pas que « Serveur externe » envoie chaque phrase reconnue à son adresse.</td></tr>" +
			"<tr><td>Le message « Reconnaissance indisponible »</td><td>La reconnaissance sur un autre ordinateur est choisie, mais aucune adresse n'est définie. Saisissez l'adresse ou revenez à « Sur cet ordinateur ».</td></tr>" +
			"<tr><td>Le post-traitement ne change rien</td><td>Aucun prompt n'est coché, aucun modèle n'est choisi, ou le serveur externe ne répond pas. La cause est écrite sur l'onglet lui-même, à côté de l'interrupteur.</td></tr>" +
			"<tr><td>Le texte est étrange, des mots sont remplacés</td><td>Jetez un œil à l'onglet « Règles » : très probablement, un remplacement ou une commande vocale s'est déclenché.</td></tr>" +
			"<tr><td>Rien de tout cela</td><td>« Système » → « Ouvrir le journal ». L'application y note tout ce qui la concerne, et la cause est en général écrite en toutes lettres.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\" style=\"margin-top:16px\">Vous n'avez pas trouvé de réponse ? Écrivez un e-mail depuis l'onglet « Contacts » ou signalez le problème dans le dépôt. L'auteur lit les deux.</p>",
		"S_WIZ_HELLO":      "Deux minutes de configuration",
		"S_WIZ_HELLO_TEXT": "{app} transforme votre voix en texte à l'endroit du curseur : maintenez le raccourci, dites une phrase, relâchez — le texte est là. Tout tourne sur votre machine, le son n'en sort jamais.",
		"S_WIZ_LATER":      "Tout ce que nous choisissons ici se modifie ensuite dans les paramètres.",
		"S_WIZ_MODEL_TEXT": "Le modèle adapté à votre langue est choisi pour vous et se télécharge en arrière-plan.",
		"S_WIZ_PICKED":     "Choisi pour : %s",
		"S_WIZ_DL_BG":      "Téléchargement en arrière-plan, vous pouvez continuer",
		"S_WIZ_DL_FAIL":    "Le téléchargement s’est arrêté : %s",
		"S_WIZ_RETRY":      "Réessayer",
		"S_WIZ_TRY_DL":     "Le modèle est encore en cours de téléchargement (%d%%). Le champ fonctionnera dès qu’il sera prêt.",
		"S_WIZ_TRY_LOAD":   "Chargement du modèle…",
		"S_WIZ_TRY_LIVE":   "Avec %s, les mots s’affichent sur le bandeau pendant que vous parlez encore.",
		"S_WIZ_DONE_DL":    "Le modèle est encore en cours de téléchargement. La dictée fonctionnera d’elle-même dès qu’il sera en place.",
		"S_WIZ_INPUT_TEXT": "C'est la combinaison que vous maintiendrez en parlant. Dites quelque chose et vérifiez que la barre de niveau bouge.",
		"S_WIZ_T_TRY":      "Essai",
		"S_WIZ_TRY_PH":     "le texte apparaîtra ici",
		"S_WIZ_T_DONE":     "C'est prêt",
		"S_WIZ_DONE_TEXT":  "{app} vit dans la zone de notification : clic gauche sur l'icône pour les paramètres, clic droit pour le menu. Vous pouvez dicter dans toute fenêtre dotée d'un curseur de saisie.",
		"S_AUTORUN":        "Démarrer avec Windows",
		"S_AUTORUN_SUB":    "Une entrée au démarrage de l'utilisateur courant",
		"S_WIZ_SKIP":       "Passer",
		"S_WIZ_BACK":       "Retour",
		"S_WIZ_NEXT":       "Suivant",
		"S_WIZ_FINISH":     "Terminer",
		"S_WIZ_WAIT":       "J'attends la première phrase…",
		"S_WIZ_HEARD":      "Entendu :",
		"S_WIZ_HAVE":       "Tout le nécessaire est déjà téléchargé",
		"S_WIZ_TRY_TEXT":   "Placez le curseur dans le champ ci-dessous, maintenez %s, dites une phrase et relâchez.",
	}
	settingsStrings["es"] = map[string]string{
		"S_SUBS_ON": "Los subtítulos están en marcha",
		"S_SUBS_HERO_HINT": "inícialos — una llamada o un vídeo se vuelven texto en pantalla",
		"S_SUBS_HERO_START": "Iniciar manualmente",
		"S_SUBS_HERO_STOP": "Detener",
		"S_UPDATED_TO": "Actualizado a la versión %s",
		"S_SUBS_HERO_LIVE": "%s · palabras a medida que se dicen",
		"S_SUBS_HERO_PHRASES": "%s · texto tras cada frase",
		"S_NAV_SUBS": "Subtítulos y traducción",
		"S_SUBS_HINT": "La aplicación transcribe lo que suena en el ordenador —una llamada, un vídeo— y muestra las palabras en una ventana encima de las demás.",
		"S_SUBS_NOTICE": "Las personas con las que hablas deben saber que se transcribe lo que dicen.",
		"S_SUBS_START": "Iniciar subtítulos",
		"S_SUBS_STOP": "Detener subtítulos",
		"S_SUBS_OFF": "Los subtítulos están apagados",
		"S_SUBS_LOADING": "Cargando %s…",
		"S_SUBS_LISTEN_LIVE": "Escuchando el sonido del ordenador · %s, palabras a medida que se dicen",
		"S_SUBS_LISTEN_PHRASES": "Escuchando el sonido del ordenador · %s, texto tras cada frase",
		"S_SUBS_RESTARTING": "El reconocimiento se está reiniciando…",
		"S_SUBS_LANG": "Idioma del habla",
		"S_SUBS_LANG_SUB": "El idioma de lo que escuchas, aparte del idioma de dictado",
		"S_SUBS_M_LIVE": "Lo escribirá %s: las palabras aparecen a medida que se dicen.",
		"S_SUBS_M_PHRASES": "Lo escribirá %s: el texto aparece cuando termina cada frase.",
		"S_SUBS_M_ABSENT": "Para este idioma está elegido %s, pero no está instalado.",
		"S_SUBS_M_WHISPER": "%s es un modelo Whisper: en un procesador necesita muchos segundos por frase, así que el texto irá muy por detrás del habla. Para subtítulos va mejor un modelo de streaming o uno rápido.",
		"S_SUBS_GO_MODELS": "Abrir «Idiomas»",
		"S_SUBS_REMOTE": "El reconocimiento se hace en otro ordenador: cada frase se envía a ese servidor.",
		"S_SUBS_TR": "Traducción",
		"S_SUBS_TR_ONLY_SUB": "lo que se oye queda oculto, la ventana no se divide",
		"S_SUBS_FPK_ABSENT": "No descargado",
		"S_SUBS_TR_LANG": "Idioma de traducción",
		"S_SUBS_SENT": "Traducir frases enteras",
		"S_SUBS_SENT_SUB": "un modelo detecta por el sentido dónde termina la frase, y se traduce entera; la traducción llega un poco más tarde",
		"S_SUBS_SENT_NONE": "Todavía no hay ningún modelo para esto.",
		"S_PUNCT_FOR": "para los subtítulos: encuentra el final de la frase",
		"S_PUNCT_USED": "se usa para los subtítulos: encuentra el final de la frase",
		"S_PUNCT_TIP": "un modelo de puntuación en el procesador: detecta por el sentido dónde termina la frase, en 89 idiomas",
		"S_PUNCT_DEL_USED": "El modelo «%s» %s. ¿Eliminarlo? Los subtítulos volverán a traducirse según las pausas del habla.",
		"S_SUBS_TR_MISS_MODEL_GET": "Está elegida la opción «Alta calidad», pero el modelo de traducción todavía se está descargando, así que por ahora el texto se muestra tal como se oyó.",
		"S_SUBS_TR_MISS_PACK_GET": "Está elegida la opción «Rápido», pero el paquete de idioma %s todavía se está descargando, así que por ahora el texto se muestra tal como se oyó.",
		"S_SUBS_TR_MISS_PACKS": "Está elegida la opción «Rápido», pero no hay ningún paquete de idioma para este idioma de traducción, así que el texto se muestra tal como se oyó.",
		"S_SUBS_TR_MISS_PACKS_GET": "Está elegida la opción «Rápido», pero el paquete de idioma todavía se está descargando, así que por ahora el texto se muestra tal como se oyó.",
		"S_SUBS_Q_HINT": "un modelo en la tarjeta gráfica: la traducción llega frase a frase, un momento después del habla",
		"S_SUBS_F_HINT": "un motor ligero que funciona sin tarjeta gráfica: traduce una frase en unas centésimas de segundo, de forma más literal que el modelo",
		"S_SUBS_F_USED": "ocupado",
		"S_SUBS_F_NONE": "ninguno",
		"S_SUBS_F_GETTING": "descargando… %s %",
		"S_SUBS_F_AUTO": "El idioma del habla se reconoce por las primeras palabras; se traduce el habla que tiene paquete.",
		"S_SUBS_F_TWO": "%s se traduce en dos pasos: primero al inglés y luego al %s.",
		"S_SUBS_F_TO_DE": "alemán",
		"S_SUBS_F_TO_ES": "español",
		"S_SUBS_F_TO_FR": "francés",
		"S_SUBS_F_TO_IT": "italiano",
		"S_SUBS_F_TO_PL": "polaco",
		"S_SUBS_F_TO_UK": "ucraniano",
		"S_SUBS_F_TO_RU": "ruso",
		"S_SUBS_F_ADD": "Añadir paquete",
		"S_SUBS_ADD_TITLE": "Añadir un paquete de idioma",
		"S_SUBS_ADD_HAVE": "ya descargado",
		"S_SUBS_ADD_HINT": "El motor ligero solo tiene paquetes desde y hacia el inglés. Los demás pares se traducen en dos pasos —primero al inglés y luego desde él— y necesitan los dos paquetes.",
		"S_SUBS_PACK_DLG": "Descargar el paquete de idioma",
		"S_SUBS_PACK_ASK": "El paquete de idioma «%s» no está descargado (%s). ¿Empezar la descarga?",
		"S_SUBS_API_HINT": "Un servidor externo traduce los subtítulos: OpenAI, Groq, su propio vLLM — cualquiera con API compatible. Es el mismo servidor que el del posprocesado: si lo cambia aquí, también cambia allí.",
		"S_SUBS_API_NONE": "sin configurar",
		"S_SUBS_API_WARN": "⚠ El texto reconocido de los subtítulos irá a esta dirección. El audio nunca sale. La clave se guarda cifrada.",
		"S_SUBS_API_CLEAR_MORE": "Los subtítulos se quedan sin traducción hasta que elija otro traductor.",
		"S_SUBS_ROWS_SUB": "con la traducción activada, en cada parte de la ventana",
		"S_SUBS_ROWS_SUB_COLS": "con la traducción en dos columnas, el doble: allí las líneas son la mitad de largas",
		"S_SUBS_LAYOUT": "Disposición",
		"S_SUBS_LAYOUT_ROWS": "en dos filas",
		"S_SUBS_LAYOUT_COLS": "en dos columnas",
		"S_SUBS_LAYOUT_ONLY": "solo traducción",
		"S_SUBS_ROWS_SUB_ONLY": "la ventana no se divide: tantas filas en toda la ventana",
		"S_SUBS_LAYOUT_TIP": "el límite entre las partes se arrastra con el ratón",
		"S_SUBS_TR_SAME": "El idioma de la traducción es el mismo que el idioma del habla: no hay nada que traducir.",
		"S_SUBS_WHO_QUALITY": "Alta calidad",
		"S_SUBS_WHO_TITLE": "Traductor",
		"S_LISTEN_TITLE": "Qué escuchar",
		"S_LISTEN_LEAD": "Los subtítulos escuchan todo el sonido del ordenador o solo los programas que elijas: por ejemplo, solo la llamada, sin música ni notificaciones.",
		"S_LISTEN_ALL": "Todo el sonido del ordenador",
		"S_LISTEN_ALL_HINT": "todo lo que reproduce el ordenador: llamadas, vídeos, música, notificaciones",
		"S_LISTEN_APPS": "Programas elegidos",
		"S_LISTEN_APPS_HINT": "solo lo que reproducen los programas que actives abajo",
		"S_LISTEN_HEAD": "Programas con sonido",
		"S_LISTEN_REFRESH": "Actualizar",
		"S_LISTEN_PLAY": "reproduce sonido",
		"S_LISTEN_QUIET": "en silencio",
		"S_LISTEN_GONE": "no está abierto",
		"S_LISTEN_WHOLE": "Se elige el programa entero: las pestañas del navegador no se pueden separar.",
		"S_LISTEN_EMPTY": "Ahora ningún programa reproduce sonido. Pon sonido en el programa que necesites y pulsa «Actualizar».",
		"S_LISTEN_WAIT": "Los subtítulos empezarán a escuchar en cuanto uno de los programas elegidos reproduzca sonido.",
		"S_LISTEN_NONE": "Activa al menos un programa; si no, los subtítulos no tienen nada que escuchar.",
		"S_LISTEN_CANT": "En este ordenador, Windows no entrega el sonido de un solo programa. Los subtítulos escuchan todo el sonido.",
		"S_LISTEN_MIC": "Oír también mi micrófono",
		"S_LISTEN_MIC_SUB": "tu voz también irá a los subtítulos y a la traducción; usa auriculares, o el micrófono oirá a los demás por segunda vez",
		"S_LISTEN_ON": "escuchan %s",
		"S_LISTEN_ON_ALL": "escuchan todo el sonido del ordenador y el micrófono",
		"S_LISTEN_OFF": "inícialos — el habla de %s se vuelve texto en pantalla",
		"S_LISTEN_OFF_ALL": "inícialos — el sonido del ordenador y el micrófono se vuelven texto en pantalla",
		"S_LISTEN_OFF_NONE": "activa programas en la pestaña «%s»: los subtítulos solo los escucharán a ellos",
		"S_LISTEN_WAIT1": "esperan a %s: el programa aún no reproduce sonido",
		"S_LISTEN_WAITN": "esperan a %s: ninguno reproduce sonido aún",
		"S_LISTEN_WAIT0": "esperan: activa al menos un programa en la pestaña «%s»",
		"S_LISTEN_STATE1": "Los subtítulos esperan a %s: el programa aún no reproduce sonido",
		"S_LISTEN_STATEN": "Los subtítulos esperan a %s: ninguno reproduce sonido aún",
		"S_LISTEN_STATE0": "Los subtítulos esperan: activa al menos un programa abajo",
		"S_LISTEN_AND": " y ",
		"S_LISTEN_SEP": ", ",
		"S_LISTEN_MORE_ON": "one:%d programa más|other:%d programas más",
		"S_LISTEN_MORE_OFF": "one:%d programa más|other:%d programas más",
		"S_LISTEN_MORE_WAIT": "one:%d programa más|other:%d programas más",
		"S_LISTEN_MIC_ON": "el micrófono",
		"S_LISTEN_MIC_OFF": "del micrófono",
		"S_LISTEN_MICQ1": "escuchan el micrófono; %s aún no reproduce sonido",
		"S_LISTEN_MICQN": "escuchan el micrófono; los programas elegidos aún no reproducen sonido",
		"S_LISTEN_MICQ0": "escuchan el micrófono; no hay programas elegidos",
		"S_SUBS_WHO_SERVER": "Servidor externo",
		"S_SUBS_TRM_CHECKING": "Comprobando el archivo…",
		"S_SUBS_TRM_READY": "Listo",
		"S_SUBS_TRM_RUNNING": "Listo, cargado en la tarjeta gráfica",
		"S_SUBS_TRM_BAD": "El archivo de la carpeta models está dañado o incompleto",
		"S_SUBS_TRM_ERR": "No descargado: %s",
		"S_SUBS_TRM_SMALL": "Este ordenador no puede usarlo: hace falta una tarjeta gráfica con %s GB de memoria propia o más, la tuya tiene %s GB.",
		"S_SUBS_TRM_INTEGRATED": "Este ordenador no puede usarlo: solo tiene gráficos integrados, que comparten la memoria del ordenador.",
		"S_SUBS_TRM_NOCARD": "Este ordenador no puede usarlo: Windows no informa de ninguna tarjeta gráfica.",
		"S_SUBS_TRM_UNKNOWN": "Este ordenador no puede usarlo: esta versión de Windows no describe su tarjeta gráfica.",
		"S_SUBS_TRM_DOWN": "No se inició: %s",
		"S_SUBS_TRM_DEL_SURE": "¿Eliminar?",
		"S_SUBS_TRM_W_VULKAN": "el controlador gráfico no ofrece Vulkan",
		"S_SUBS_TRM_W_DEVICE": "el motor no ve esta tarjeta gráfica",
		"S_SUBS_TRM_W_MEMORY": "no hay suficiente memoria libre en la tarjeta gráfica",
		"S_SUBS_TRM_W_CRASH": "el motor se detuvo durante la carga",
		"S_SUBS_TRM_W_TIMEOUT": "el motor no respondió a tiempo",
		"S_SUBS_TRM_W_PORT": "su puerto lo ocupa otro programa",
		"S_SUBS_TRM_W_EXE": "falta llama-server-gpu.exe junto al programa",
		"S_NAV_MEET": "Resúmenes",
		"S_MEET_HINT": "de las conversaciones de más de un minuto que los subtítulos guardaron en un archivo",
		"S_MEET_FIND": "Buscar en resúmenes…",
		"S_MEET_EMPTY": "Aquí aparecerán las conversaciones que los subtítulos guarden en un archivo.",
		"S_MEET_SUM": "Resumen",
		"S_MEET_AUTO": "Escribir el resumen justo después de la reunión",
		"S_MEET_AUTO_SUB": "cuando detengas los subtítulos, si la conversación duró más de cinco minutos",
		"S_MEET_LANG": "Idioma del resumen",
		"S_MEET_WHO": "El resumen lo escribe %s, el mismo modelo que traduce los subtítulos. La conversación se queda en este ordenador.",
		"S_MEET_WHO_ONLY": "El resumen lo escribe %s. La conversación se queda en este ordenador.",
		"S_MEET_WHO_SERVER": "El resumen lo escribe tu servidor, el mismo que traduce los subtítulos. El texto de la conversación se envía a él.",
		"S_MEET_NEED": "El resumen necesita el modelo %s, %s.",
		"S_MEET_GETTING": "Descargando %s · %s",
		"S_MEET_NOCARD": "El resumen necesita una tarjeta gráfica con 4 GB de memoria, y este ordenador no la tiene.",
		"S_MEET_NOSAVE": "La transcripción no se guarda, aquí no aparecerán reuniones nuevas.",
		"S_MEET_SAVE_ON": "Activar el guardado",
		"S_MEET_MAKE": "Escribir el resumen",
		"S_MEET_RETRY": "Intentar de nuevo",
		"S_MEET_REDO": "Escribir de nuevo",
		"S_MEET_DEL": "Eliminar la reunión",
		"S_MEET_BACK": "Todos los resúmenes",
		"S_MEET_STOP": "Detener",
		"S_MEET_FILE": "Abrir el archivo de la transcripción",
		"S_MEET_PLACE": "Mostrar este momento de la conversación",
		"S_MEET_ST_QUEUE": "espera su turno…",
		"S_MEET_ST_SUBS": "espera a que terminen los subtítulos…",
		"S_MEET_ST_MODEL": "espera el modelo…",
		"S_MEET_ST_LOAD": "carga el modelo…",
		"S_MEET_ST_READ": "lee la conversación…",
		"S_MEET_ST_WRITE": "escribe el resumen…",
		"S_MEET_ST_READ_N": "lee la conversación, parte %s de %s…",
		"S_MEET_ST_WRITE_N": "escribe el resumen, parte %s de %s…",
		"S_MEET_BRIEF": "En breve",
		"S_MEET_DECIDED": "Decidido",
		"S_MEET_TODO": "Por hacer",
		"S_MEET_OPEN": "Preguntas abiertas",
		"S_MEET_TOPICS": "De qué se habló",
		"S_MEET_N_DECIDED": "decidido %s",
		"S_MEET_N_TODO": "por hacer %s",
		"S_MEET_N_OPEN": "preguntas %s",
		"S_MEET_TALK": "Conversación",
		"S_MEET_TR": "traducción",
		"S_MEET_ORIG": "original",
		"S_MEET_NONE": "Aún no hay resumen",
		"S_MEET_DEL_ASK": "¿Eliminar la reunión «%s»? La transcripción y todo lo que le pertenece irán a la Papelera de reciclaje de Windows.",
		"S_MEET_DEL_GONE": "¿Eliminar la reunión «%s»? La transcripción y todo lo que le pertenece se eliminarán para siempre: esta unidad no tiene Papelera de reciclaje.",
		"S_MEET_DEL_TITLE": "Eliminar una reunión",
		"S_MEET_BUSY": "Esta reunión no se puede eliminar ahora: su resumen todavía se está escribiendo.",
		"S_MEET_ERR": "El resumen no salió: %s.",
		"S_MEET_W_EMPTY": "el modelo devolvió una respuesta vacía",
		"S_MEET_W_FILE": "el archivo no se escribió",
		"S_MEET_W_WINDOW": "el contexto del modelo de tu servidor es demasiado pequeño para esta conversación",
		"S_MEET_W_NOSERVER": "el servidor no respondió",
		"S_MEET_W_SERVER": "el servidor respondió con un error (%s)",
		"S_SUBS_TRM_DL": "Descargar",
		"S_SUBS_TRM_CANCEL": "Cancelar",
		"S_SUBS_TRM_DEL": "Eliminar",
		"S_SUBS_TRM_TERMS": "Condiciones de uso del modelo",
		"S_SUBS_Q_AUTO": "El traductor deduce por sí mismo el tema de la conversación y sus términos, a partir de lo que ya se ha dicho.",
		"S_TRM_F_G4": "más precisa con los términos",
		"S_TRM_F_G3": "el modelo anterior",
		"S_TRM_F_TG": "el texto más fluido; no tiene en cuenta el tema de la conversación",
		"S_TRM_F_EU": "idiomas europeos; necesita una tarjeta gráfica de 8 GB o más",
		"S_TRM_OWN_TIP": "el archivo %s de la carpeta models",
		"S_TRM_OWN_WARN": "sin comprobar: puede que la traducción no funcione",
		"S_TRM_NOFIT": "no cabe: hace falta una tarjeta gráfica de %s GB o más, la tuya tiene %s GB",
		"S_TRM_VRAM": "memoria de la tarjeta gráfica: %s GB",
		"S_TRM_NOTOPIC": "no tiene en cuenta el tema de la conversación",
		"S_TRM_DISK": "%s en disco",
		"S_TRM_NONE": "Todavía no hay ningún modelo de traducción.",
		"S_TRM_GET": "Descargar %s · %s",
		"S_TRM_LIB_TIP": "un modelo de traducción en la tarjeta gráfica: %s",
		"S_TRM_LIB_FOR": "para traducir los subtítulos: %s",
		"S_TRM_REC": "recomendado",
		"S_TRM_FITS": "cabe en la tarjeta gráfica",
		"S_SUBS_TR_MISS_CARD": "Está elegida la opción «Alta calidad», pero la tarjeta gráfica de este ordenador no sirve, así que el texto se muestra tal como se oyó.",
		"S_SUBS_TR_MISS_MODEL": "Está elegida la opción «Alta calidad», pero el modelo de traducción no está descargado, así que el texto se muestra tal como se oyó.",
		"S_SUBS_TR_MISS_START": "Está elegida la opción «Alta calidad», pero el modelo de traducción no se inició en la tarjeta gráfica, así que hasta el próximo inicio de los subtítulos el texto se muestra tal como se oyó.",
		"S_SUBS_TR_MISS_SERVER": "Está elegida la opción «Servidor externo», pero no está configurado, así que el texto se muestra tal como se oyó.",
		"S_SUBS_WHO_FAST": "Rápido",
		"S_SUBS_FPK": "paquetes de idioma",
		"S_SUBS_FPK_CHECKING": "Comprobando los archivos…",
		"S_SUBS_FPK_BAD": "Un archivo del paquete está dañado o incompleto",
		"S_SUBS_FPK_ERR": "No descargado: %s",
		"S_SUBS_FPK_EXE": "falta fast-translator.exe junto al programa",
		"S_SUBS_TR_MISS_PACK": "Está elegida la opción «Rápido», pero el paquete de idioma %s no está descargado, así que el texto se muestra tal como se oyó.",
		"S_SUBS_TR_MISS_LANG": "Está elegida la opción «Rápido», pero el idioma del habla no se pudo reconocer por las palabras, así que hasta el próximo inicio de los subtítulos el texto se muestra tal como se oyó.",
		"S_SUBS_TR_MISS_FAST": "Está elegida la opción «Rápido», pero el motor de traducción ligero no se inició, así que hasta el próximo inicio de los subtítulos el texto se muestra tal como se oyó.",
		"S_SUBS_KEY": "Atajo de teclado",
		"S_SUBS_KEY_SUB": "Inicia y detiene los subtítulos desde cualquier ventana",
		"S_SUBS_SAVE": "Guardar la transcripción",
		"S_SUBS_SAVE_SUB": "Un archivo de texto por sesión en la carpeta transcripts junto al programa, y un segundo con la traducción cuando la traducción está activada",
		"S_SUBS_FOLDER": "Carpeta de transcripciones",
		"S_SUBS_WINDOW": "Ventana de subtítulos",
		"S_SUBS_ROWS": "Filas de texto",
		"S_SUBS_SIZE": "Tamaño del texto",
		"S_SUBS_SIZE_S": "Pequeño",
		"S_SUBS_SIZE_M": "Mediano",
		"S_SUBS_SIZE_L": "Grande",
		"S_SUBS_BOX": "Tamaño de la ventana",
		"S_SUBS_BOX_SUB": "arrastra los bordes y las esquinas de la ventana con el ratón; el tamaño se recuerda para cada resolución de pantalla y «Filas de texto» vale mientras no lo haya",
		"S_SUBS_BOX_BTN": "Restablecer el tamaño",
		"S_SUBS_BOX_DONE": "La ventana vuelve a su tamaño predeterminado",
		"S_SUBS_FREE": "Sitio propio",
		"S_SUBS_FREE_SUB": "la ventana se puede arrastrar a cualquier parte, el sitio se recuerda para cada resolución de pantalla",
		"S_SUBS_POS": "Dónde mostrar la ventana",
		"S_SUBS_POS_SCHEME_SUB": "haz clic en la pantalla: la ventana se coloca ahí",
		"S_SUBS_POS_DRAG_SUB": "arrastra la marca o la propia ventana: se coloca donde quieras",
		"S_SUBS_MON": "Pantalla",
		"S_SUBS_MON_SUB": "en qué monitor mostrar la ventana de subtítulos",
		"S_TITLE": "{app} — Ajustes", "S_DICT_HINT": "Términos, nombres y abreviaturas separados por comas — una pista para el oído, no comandos. Vale para Whisper; el ruso a través de GigaAM lo ignora. El conjunto por defecto sigue al idioma de reconocimiento hasta que escribas el tuyo.",
		"S_TR_DEFAULT": "Cambiar el idioma de salida del texto", "S_TR_TARGET": "Idioma de salida del texto por defecto", "S_TR_ASK": "Preguntar el idioma de salida del texto", "S_TR_ASK_NEVER": "No preguntar — traducir enseguida",
		"S_SRCLANG_SUB": "usted lo habla; determina el modelo de reconocimiento",
		"S_TR_LANGS_SUB": "estos idiomas serán botones en la barra al insertar",
		"S_TR_UNAVAIL": "%s no sabe traducir — el texto se quedará en el idioma de origen",
		"S_TR_GET_WHISPER": "Descargar %s para traducir (%d MB)",
		"S_TR_STANDIN": "%s no sabe traducir — la barra ofrecerá %s en su lugar",
		"S_TR_LOCK": "%s no se puede quitar de la lista — es el idioma de salida del texto por defecto. Elija otro idioma por defecto y entonces %s podrá excluirse.",
		"S_TR_LOCK_OK": "Entendido",
		"S_TR_ONE": "Hay varios idiomas marcados, pero sin preguntar la traducción irá siempre a uno — %s (idioma de salida por defecto). Los demás quedan marcados pero deshabilitados.",
		"S_TR_NOMODEL": "%s no sabe traducir. Si continúa, la traducción se apagará y no estará disponible mientras trabaje este modelo.",
		"S_TR_CONFIRM": "Confirmar",
		"S_TR_ASK_ALWAYS": "Preguntar cada vez", "S_TR_ASK_TIMEOUT": "Preguntar, con tiempo límite", "S_TR_SECONDS": "Tiempo, s",
		"S_TR_LANGS": "Idiomas del diálogo",
		"S_LLM_HINT": "Los perfiles marcados se aplican uno tras otro, de arriba abajo, en el dictado normal. Nada marcado: el texto se inserta tal cual.",
		"S_PROF_ADD": "Añadir", "S_PROF_NAME": "Nombre", "S_PROF_PROMPT": "Prompt", "S_PROF_TEST": "Prueba",
		"S_HOTKEY": "Atajo de teclado", "S_CHANGE": "Cambiar…", "S_UILANG": "Idioma de la interfaz", "S_AUTO": "Como el sistema",
		"S_SEC_SOUND": "Sonido", "S_BEEP": "Señales sonoras", "S_SOUND": "Sonido de señal",
		"S_SND_SPEECH": "Voz de Windows", "S_SND_CHIME": "Campanilla", "S_SND_SOFT": "Suave", "S_SND_MARIMBA": "Marimba",
		"S_SND_BLIP": "Blip", "S_SND_POP": "Pop",
		"S_AUTOENTER": "Pulsar Enter tras insertar (envío auto)", "S_RESTORE": "Restaurar portapapeles tras insertar",
		"S_NAV_HISTORY": "Historial", "S_HIST_ON": "Guardar el historial de dictados", "S_HIST_ON_SUB": "solo texto, en este equipo; el audio nunca se guarda",
		"S_HIST_DAYS": "Cuántos días guardar", "S_HIST_MAX": "Cuántas entradas guardar",
		"S_HIST_SKIP": "No registrar nunca desde estos programas", "S_HIST_SKIP_SUB": "separados por comas: keepass.exe, 1password.exe", "S_SKIP_ADD_DLG": "Añadir un programa", "S_SKIP_EDIT_DLG": "Editar el programa", "S_SKIP_NAME": "Nombre del programa", "S_SKIP_NAME_SUB": "El nombre del archivo sin ruta: keepass.exe. Un asterisco final atrapa todas las versiones: 1password*", "S_SKIP_OPEN": "Programas abiertos ahora", "S_SKIP_REFRESH": "Actualizar la lista", "S_SKIP_PICKED": "%d de %d elegidos", "S_SKIP_NONE": "Nada elegido", "S_SKIP_EMPTY": "La lista está vacía — el historial se guarda de todos los programas", "S_SKIP_ADD_BTN": "Añadir un programa", "S_SKIP_HINT": "Lo que dicte en estos programas nunca llega al historial. El pegado funciona como siempre.",
		"S_HIST_LIST": "Entradas", "S_HIST_CLEAR": "Vaciar", "S_HIST_TILL": "hasta %s", "S_HIST_TILL1": "hasta mañana", "S_HIST_TILL_FULL": "Se borrará el %s — se guarda %s", "S_HIST_LIST_HINT": "Lo que se dictó: copiar, pegar en cualquier ventana o borrar.", "S_HIST_COPY": "Copiar",
		"S_HIST_KEEP": "Cuánto tiempo guardar",
		"S_UNIT_MIN": "minutos",
		"S_UNIT_HOUR": "horas",
		"S_UNIT_DAY": "días",
		"S_HIST_FIND": "Buscar en el historial…", "S_HIST_EMPTY": "Todavía no hay historial", "S_HIST_ASK": "¿Eliminar todo el historial de dictados?",
		"S_SEC_CMD": "Comandos de voz", "S_CMD_HINT": "Lo que dices se convierte en un salto de línea, un signo, una cancelación, el borrado de la última inserción o una forma para la frase en vez de acabar en el texto. Se buscan como palabras completas y se aplican de arriba abajo, después de los reemplazos; los comandos de forma actúan al final del dictado.",
		"S_CMD_ADD": "Añadir un comando", "S_CMD_PRESET": "Añadir los habituales", "S_CMD_PH": "la frase que dirás",
		"S_CMD_NEWLINE": "salto de línea", "S_CMD_PARAGRAPH": "nuevo párrafo", "S_CMD_TEXT": "insertar texto", "S_CMD_CANCEL": "cancelar el dictado",
		"S_CMD_TEXT_PH": "qué insertar", "S_CMD_EMPTY": "Todavía no hay comandos", "S_CMD_DEL": "Eliminar el comando",
		"S_CMD_P_NEWLINE": "nueva línea", "S_CMD_P_PARAGRAPH": "nuevo párrafo", "S_CMD_P_CANCEL": "cancelar",
		"S_CMD_UNDO": "borrar la última inserción", "S_CMD_HEADING": "convertir en título", "S_CMD_LIST": "convertir en lista",
		"S_CMD_CAPITAL": "mayúscula inicial", "S_CMD_QUOTES": "poner entre comillas", "S_CMD_NOSTOP": "quitar el punto final",
		"S_CMD_HEADING_PH": "signo antes del título, p. ej. #", "S_CMD_LIST_PH": "palabras que unen el último elemento, p. ej. y", "S_CMD_QUOTES_PH": "signos de apertura y cierre, p. ej. «»",
		"S_CMD_END_NOTE": "Dilo al final del dictado; dicho solo, da forma al siguiente.",
		"S_CMD_UNDO_NOTE": "Dilo solo. Borra lo último que se insertó si desde entonces no has escrito ni hecho clic y la ventana es la misma; el texto que ya estaba nunca se toca.",
		"S_CMD_P_UNDO": "borra eso", "S_CMD_P_HEADING": "como título", "S_CMD_P_LIST": "como lista", "S_CMD_P_CAPITAL": "con mayúscula",
		"S_CMD_P_QUOTES": "entre comillas", "S_CMD_P_NOSTOP": "sin punto", "S_CMD_P_AND": "y, e", "S_CMD_P_MARKS": "«»",
		"S_SEC_REPLACE": "Reemplazos tras el reconocimiento", "S_REPLACE_HINT": "Lo que se oyó mal se convierte en lo que querías decir, justo tras el reconocimiento y antes de los prompts. Se aplican de arriba abajo.",
		"S_REPL_WHOLE_FULL": "Solo palabras completas", "S_REPL_CASE_FULL": "Distinguir mayúsculas y minúsculas", "S_CMD_ACTION": "Acción",
		"S_FM_ADD": "Añadir",
		"S_TIP_REPL_LANG": "La regla solo actúa cuando dictas en el idioma elegido. «todos los idiomas» — actúa siempre.",
		"S_TIP_REPL_CASE": "Las mayúsculas y minúsculas importan: «git» y «Git» son palabras distintas. Desactivado — se ignora.",
		"S_TIP_REPL_WHOLE": "El reemplazo solo actúa si el texto forma una palabra aparte. Desactivado — también dentro de otras palabras.",
		"S_TIP_CMD_ACTION": "Qué ocurre al decir la frase: salto de línea, nuevo párrafo, tu propio texto, cancelar el dictado, borrar la última inserción o dar forma a la frase: título, lista, mayúscula inicial, comillas o sin punto final.",
		"S_LIST_FILTER_PH": "buscar…",
		"S_REPL_DEL": "Eliminar el reemplazo",
		"S_LIST_NOTHING": "No se encontró nada: «%s»",
		"S_FM_T_REPL_ADD": "Añadir un reemplazo", "S_FM_T_REPL_EDIT": "Editar el reemplazo",
		"S_FM_T_CMD_ADD": "Añadir una orden", "S_FM_T_CMD_EDIT": "Editar la orden",
		"S_MT_DEL": "Eliminar el modelo", "S_MT_DEL_PROMPT": "Eliminar el prompt", "S_MT_DL": "Descargar el modelo",
		"S_MT_TR_OFF": "Apagar la traducción", "S_MT_TR_ONE": "Traducir sin preguntar", "S_MT_TR_LOCK": "Idioma de salida por defecto",
		"S_MT_REMOTE": "Servidor remoto", "S_MT_POST": "Servidor externo", "S_MT_HIST": "Vaciar el historial",
		"S_MT_RESET": "Restablecer los ajustes", "S_MT_EXE": "Ruta del servidor",
		"S_DICT_ADD": "Añadir una palabra", "S_FM_T_DICT_ADD": "Añadir una palabra", "S_DICT_EMPTY": "Aún no hay palabras",
		"S_DICT_ADD_PH": "una palabra o varias separadas por comas",
		"S_DICT_NOMODEL": "El modelo actual %s no admite el diccionario: solo los modelos Whisper lo leen.",
		"S_OV_FREE": "Sitio propio", "S_OV_FREE_SUB": "la barra se puede arrastrar a cualquier parte",
		"S_OVPOS_DRAG_SUB": "arrastra la barra con el ratón: se coloca donde quieras",
		"S_OVMON_N": "Pantalla %d",
		"S_POST_ENABLE": "Activar el posprocesado",
		"S_API_SUM_URL": "dirección", "S_API_SUM_MODEL": "modelo", "S_API_SUM_KEY": "clave", "S_API_SUM_TIMEOUT": "espera",
		"S_API_SUM_STATE": "estado", "S_API_NO_MODEL": "sin indicar",
		"S_API_NONE": "sin configurar: el posprocesado va en local",
		"S_POSTAPI_SETUP": "Configurar", "S_API_EDIT": "Cambiar", "S_API_KEY_DEL": "Eliminar la clave", "S_API_DLG": "Servidor externo",
		"S_LLM_BLOCK": "Modelos instalados", "S_LLM_IN_MEM": "en memoria", "S_LLM_EJECT": "Descargar de la memoria", "S_LLM_FOUND": "%d encontrados", "S_LLM_NOSEARCH": "sin búsqueda todavía", "S_LLM_SEARCH_HINT": "Escriba el nombre del modelo y pulse «Buscar»", "S_LLM_INSTALLED": "instalados",
		"S_LLM_SUM_MODEL": "modelo", "S_LLM_SUM_SIZE": "tamaño", "S_LLM_SUM_COUNT": "instalados", "S_LLM_SUM_RAM": "memoria",
		"S_LLM_NOPICK": "sin elegir", "S_NO_PROMPTS": "Aún no hay prompts", "S_PROF_DRAG": "arrastra para reordenar",
		"S_PROF_NAME_PH": "cómo llamar al prompt", "S_PROF_TEST_PH": "escribe una frase para probar",
		"S_PF_NEW": "Nuevo prompt", "S_PF_EDIT": "Editar el prompt",
		"S_POST_NO_MODEL": "activado, pero no hay modelo elegido", "S_POST_NO_API": "activado, pero el servidor no está configurado", "S_POST_BAD": "el servidor no respondió: %s", "S_POST_NO_PROMPT": "activado, pero ningún prompt marcado", "S_API_TEST": "Probar la conexión", "S_API_TEST_RUN": "Comprobando…", "S_API_TEST_OK": "El servidor respondió", "S_API_CLEAR": "Borrar", "S_API_CLEAR_ASK": "¿Borrar la dirección, el modelo y la clave del servidor externo? El posprocesado vuelve al modelo local.", "S_RAM_AVAIL": "Memoria disponible: %s GB de %s GB", "S_RAM_OF": "%s GB de %s GB",
		"S_REPL_ADD": "Añadir un reemplazo", "S_REPL_FROM_PH": "git hub", "S_REPL_TO_PH": "GitHub",
		"S_REPL_WHOLE": "palabras completas", "S_REPL_CASE": "mayúsculas", "S_REPL_EMPTY": "Todavía no hay reemplazos",
		"S_PASTE_DELAY": "Retraso antes de insertar", "S_PASTE_DELAY_SUB": "cuando el programa aún no acepta el texto",
		"S_OVPOS": "Dónde mostrar la barra", "S_OVPOS_SUB": "en el cursor: junto al punto de escritura; si la aplicación no lo expone, junto al puntero",
		"S_OVPOS_CARET": "En el cursor",
		"S_OVTEXT": "Mostrar el texto reconocido", "S_OVTEXT_SUB": "en la barra tras insertar, en vez del número de caracteres",
		"S_OVERLAY": "Mostrar la barra", "S_OVERLAY_SUB": "durante el dictado la pantalla muestra que se está grabando", "S_TYPEMODE": "Escritura carácter a carácter",
		"S_RECLANG": "Idioma del habla", "S_RECAUTO": "Auto",
		"S_LANG_KEY": "Atajo propio", "S_LANG_KEY_SET": "Asignar…", "S_LANG_KEY_CLEAR": "Quitar el atajo", "S_LANG_KEY_HINT": "Manténgalo pulsado para dictar en este idioma con su modelo. El atajo principal sigue usando el idioma del habla elegido arriba.",
		"S_DL": "Descargar", "S_DEL": "Borrar",
		"S_M_BASE": "rápido, PCs modestos", "S_M_SMALL": "equilibrado", "S_M_MED": "Whisper para cualquier idioma; el que traduce", "S_M_TURBO": "máx. precisión en CPU", "S_M_GIGAAM": "más preciso en ruso, puntúa por sí solo", "S_M_PARAKEET": "25 idiomas europeos, puntúa por sí solo",
		"S_THREADS":  "Hilos de CPU", "S_MINMS": "Grab. mín, ms", "S_MAXSEC": "Grab. máx, s",
		"S_AUTOSTART": "Iniciar whisper-server automáticamente", "S_PORT": "Puerto", "S_SERVEREXE": "Ruta de whisper-server", "S_SERVEREXE_SUB": "se rellena solo; cámbiela únicamente si el servidor está en otro sitio", "S_EXE_RESET": "Restablecer", "S_EXE_WARN": "La aplicación encuentra whisper-server junto a ella. Con una ruta escrita a mano, al mover la carpeta el reconocimiento dejará de arrancar. ¿Cambiarla?", "S_RESET_ALL": "Restablecer los ajustes", "S_RESET_ALL_SUB": "todo vuelve de fábrica, salvo modelos e historial", "S_RESET_ALL_BTN": "Restablecer", "S_RESET_ALL_ASK": "¿Devolver todos los ajustes de fábrica? Los modelos, el historial y los prompts se quedan.", "S_RELOAD_CFG": "Releer config.json", "S_RELOAD_CFG_SUB": "si editó el archivo a mano", "S_RELOAD_CFG_BTN": "Releer", "S_UPD_FOUND": "Está la versión %s", "S_THEME": "Color", "S_THEME_SUB": "el color de la ventana, la barra y el icono", "S_THEME_GREEN": "Verde", "S_THEME_AMBER": "Ámbar", "S_THEME_BLUE": "Azul", "S_THEME_PINK": "Rosa", "S_THEME_EDITOR": "Editor", "S_THEME_NEON": "Neón", "S_WND_MAX": "Ocupar la pantalla", "S_WND_RESTORE": "Volver al tamaño anterior", "S_WND_MIN": "Ocultar en la bandeja", "S_WND_CLOSE": "Cerrar la ventana", "S_SKIN": "Diseño", "S_SKIN_SUB": "tipografía, formas, efectos y animación", "S_SKIN_TERMINAL": "Terminal", "S_SKIN_SOFT": "Suave", "S_SKIN_PAPER": "Documento", "S_SKIN_FLUENT": "Fluent", "S_SKIN_STUDIO": "Estudio",
		"S_SERVERURL": "Servidor externo (URL)", "S_URLHINT": "Si se define, no se inicia el servidor local",
		"S_STT_SRV": "Servidor de reconocimiento",
		"S_STT_SRV_HINT": "Los modelos Whisper los ejecuta un programa aparte. Puede funcionar en este ordenador o en otro: elija cuál usar.",
		"S_SRV_LOCAL": "En este ordenador",
		"S_SRV_REMOTE": "En otro ordenador",
		"S_SRV_REMOTE_HINT": "El mismo whisper-server, arrancado en otro sitio: un servidor doméstico, una máquina con tarjeta gráfica, el ordenador de al lado.",
		"S_SRV_K_AUTO": "inicio automático",
		"S_SRV_K_FILE": "archivo",
		"S_SRV_K_ADDR": "dirección",
		"S_SRV_K_CHECK": "última comprobación",
		"S_SRV_NEAR": "whisper-server.exe junto a la aplicación",
		"S_SRV_NOADDR": "sin definir",
		"S_SRV_NOCHECK": "sin comprobar",
		"S_SRV_LOCAL_DLG": "Servidor de reconocimiento local",
		"S_SRV_ADDR": "Dirección del servidor",
		"S_SRV_ADDR_SUB": "dirección de whisper-server en la otra máquina, con el puerto",
		"S_SRV_ON": "activado",
		"S_SRV_OFF": "desactivado",
		"S_SRV_K_THREADS": "hilos de CPU",
		"S_SRV_K_PORT": "puerto",
		"S_SRV_DOWN": "Reconocimiento no disponible",
		"S_SRV_DOWN_WHY": "el servidor de reconocimiento remoto no está configurado: indique su dirección en los ajustes",
		"S_SRV_DOWN_GO": "Abrir los ajustes del servidor",
		"S_SRV_WARN_NOW": "El dictado no funciona ahora mismo: está elegido el servidor remoto, pero no tiene dirección.",
		"S_SRV_WARN_LATER": "En cuanto se elija un modelo Whisper, el reconocimiento no funcionará: falta la dirección del servidor remoto.",
		"S_SAVED":      "Guardado",
		"S_ABOUT_HTML": "<p><b>Voz → texto en la posición del cursor.</b></p><p>Coloque el cursor, mantenga el atajo, hable, suelte — el texto se inserta.</p><p>Totalmente local y sin conexión. Tecnologías: <b>Go + WinAPI</b>, <b>WebView2</b>, <b>whisper.cpp</b>, <b>llama.cpp</b>, <b>miniaudio</b>; modelos de Hugging Face.</p><p>Los logs nunca superan ~2 MB.</p>",
		  "S_SEARCH": "Buscar un ajuste…",
		"S_GRP_GENERAL": "General", "S_GRP_SPEECH": "Procesamiento de voz", "S_GRP_INFO": "Información", "S_NAV_POST": "Posprocesado", "S_NAV_HELP": "Ayuda", "S_NAV_CONTACTS": "Contactos", "S_HIST_ADD": "Añadir", "S_CONTACT_MAIL": "Correo", "S_DICT_MODEL": "Modelo de reconocimiento", "S_LIB_ACC": "precisión", "S_LIB_SPD": "velocidad",
		"S_HELP_TOC": "En esta página",
		"S_HELP_TOC_SHOW": "Mostrar el índice: la ventana se ensancha",
		"S_HELP_TOC_HIDE": "Ocultar el índice y devolver el ancho de la ventana",
		"S_CONTACT_TITLE": "Contactar",
		"S_ABOUT_DEPS": "Módulos externos",
		"S_ABOUT_DEPS_HINT": "Código ajeno integrado en la aplicación y sus licencias. Al pulsar el nombre se abre la página del proyecto.",
		"S_DEP_WHISPER": "ejecuta los modelos Whisper",
		"S_DEP_LLAMA": "posprocesado, modelos GGUF, traducción de subtítulos en la tarjeta gráfica (llama-server-gpu.exe)",
		"S_DEP_VULKAN": "cabeceras y biblioteca de importación del motor para la tarjeta gráfica; el entorno de Vulkan llega con el controlador gráfico",
		"S_DEP_BERGAMOT": "el motor de traducción ligero en el procesador (fast-translator.exe) y sus paquetes de idioma",
		"S_DEP_SHERPA": "motor de GigaAM, Parakeet, Canary, Qwen, Moonshine",
		"S_DEP_GGML": "biblioteca de tensores dentro de whisper.cpp y llama.cpp",
		"S_DEP_ONNX": "ejecuta los modelos dentro de sherpa-onnx y, como onnxruntime.dll junto al programa, el modelo de final de frase en punct-engine.exe",
		"S_DEP_WEBVIEW": "ventana de ajustes sobre WebView2",
		"S_DEP_WV2RT": "componente de Windows que dibuja esa ventana",
		"S_DEP_MALGO": "captura del micrófono",
		"S_DEP_MINIAUDIO": "capa de audio dentro de malgo",
		"S_DEP_WS": "conexión con sherpa-server",
		"S_DEP_XSYS": "llamadas a WinAPI desde Go",
		"S_DEP_WINLOADER": "carga de DLL dentro de go-webview2",
		"S_DEP_PLEX": "tipografía de la interfaz",
		"S_DEP_HF": "catálogo del que se descargan los modelos",
		"S_CONTACT_HINT": "Una pregunta personal, por correo. Un fallo o una idea es mejor anotarlos en el repositorio: allí los ve todo el mundo y se ve qué se hizo con ellos.",
		"S_CONTACT_REPO": "Repositorio",
		"S_CONTACT_ISSUES": "Fallos e ideas",
		"S_CONTACT_WRITE": "Escribir",
		"S_CONTACT_OPEN": "Abrir",
		"S_CONTACT_REPORT": "Informar",
		"S_CONTACT_COPY": "Copiar",
		"S_CONTACT_MAIL_WHY": "Una pregunta que no es para todos: un ajuste, el trabajo, algo personal.",
		"S_CONTACT_REPO_WHY": "El código del programa, todas las versiones y cómo compilarlo uno mismo.",
		"S_CONTACT_ISSUES_WHY": "Un fallo o una idea a la vista de todos, con la respuesta y lo que se hizo.",
		"S_STATE_ACTIVE": "Reconoce",
		"S_STATE_USED": "Modelos en uso",
		"S_STATE_INST": "Instalados localmente",
		"S_STATE_INST_SUB": "modelos en disco, listos para asignar",
		"S_PRESETS": "Qué modelo para qué idioma",
		"S_PRESETS_HINT": "El modelo de la fila «Auto» sirve a todos los idiomas que no tienen el suyo — en la lista aparecen en gris. Haga clic en un idioma para darle uno propio. Ese mismo modelo reconoce qué idioma se habla cuando no hay idioma de origen fijado.",
		"S_MFOLDER": "Modelo propio",
		"S_DICT_SAVE": "Guardar",
		"S_OWNM_SUB": "Añada un modelo local de reconocimiento de voz",
		"S_OWNM_ONEFILE": "Un archivo",
		"S_OWNM_FOLDERF": "Carpeta con los archivos del modelo",
		"S_OWNM_S1": "Abra la carpeta de modelos",
		"S_OWNM_S1S": "Carpeta de destino:",
		"S_OWNM_S2": "Copie el modelo",
		"S_OWNM_S2S": "Elija una de las estructuras compatibles",
		"S_OWNM_S3": "Reinicie la aplicación",
		"S_OWNM_S3S": "El modelo aparecerá para los idiomas que admite",
		"S_AS_AUTO": "como la detección automática",
		"S_REC_CHIP": "recomendado",
		"S_BACK_AUTO": "Volver a la detección automática",
		"S_LANGS_COUNT": "idiomas: %d",
		"S_LANGS_UNKNOWN": "idiomas: desconocidos",
		"S_TR_EN": "traduce a %d idiomas",
		"S_TR_LIST": "traduce: %s",
		"S_DL_GOING": "descargando:",
		"S_OPEN_FOLDER": "Abrir la carpeta",
		"S_UNLOAD_GO": "Liberar",
		"S_UNLOADED": "Liberado",
		"S_NOT_FOR_LANG": "%s no reconoce este idioma",
		"S_MANUAL_NOTE": "No se puede descargar desde la aplicación — la licencia prohíbe la redistribución. Descargue el archivo usted mismo y descomprímalo en models/moonshine-uk.",
		"S_MANUAL_LINK": "Descargar uno mismo",
		"S_HF_FIT": "solo los que caben en este equipo",
		"S_HF_HIDDEN": "ocultos: %s",
		"S_WIZ_SKIP_DL": "Descargar más tarde",
		"S_WIZ_SKIP_NOTE": "Sin modelo, el dictado no funcionará. Puede descargarlo en la pestaña «Modelos».",
		"S_M_GIGAAM2": "la generación anterior del modelo ruso: misma velocidad, pero sin puntuación",
		"S_M_MOONUK": "modelo ucraniano Moonshine: rápido y ligero, sin puntuación",
		"S_M_LOCAL": "encontrado en la carpeta models; propiedades desconocidas, por eso sin barras",
		"S_ALL_LANGS": "todos los idiomas",
		"S_NAV_LIBRARY": "Modelos",
		"S_LIB_COUNT": "one:%d modelo|other:%d modelos",
		"S_LIB_NONE": "Todavía no hay nada instalado.",
		"S_LIB_GET": "Modelos para descargar",
		"S_LIB_GET_ASR": "Para el dictado y los subtítulos — modelos que convierten la voz en texto.",
		"S_LIB_GET_TRM": "Para traducir los subtítulos — modelos de traducción, recomendamos %s.",
		"S_LIB_GET_MOVE": "Un modelo descargado pasa a «Modelos instalados».",
		"S_LIB_GET_ALL": "Todo lo que ofrece el programa ya está instalado.",
		"S_LIB_HF": "Búsqueda en Hugging Face",
		"S_LIB_HF_HINT": "Para el posprocesado — modelos que corrigen el texto. Busque un modelo y descárguelo: aparecerá en «Modelos instalados», y se activa en la pestaña «Posprocesado».",
		"S_LIB_USE_DICT": "se usa para el dictado: %s",
		"S_LIB_USE_DICT_SUBS": "se usa para el dictado: %s, y para los subtítulos",
		"S_LIB_USE_SUBS": "se usa para los subtítulos",
		"S_LIB_USE_POST": "se usa para el posprocesado",
		"S_LIB_USE_TR": "se usa para traducir los subtítulos",
		"S_LIB_UNUSED": "sin uso",
		"S_LIB_TURN_ON": "activar:",
		"S_LIB_DEL_USED": "El modelo «%s» %s. ¿Eliminarlo? Allí habrá que elegir otro modelo.",
		"S_LIB_DEL_LANGS": "El modelo «%s» %s. ¿Eliminarlo? En su lugar trabajará el modelo de «Auto».",
		"S_LIB_DEL_NOAUTO": "El modelo «%s» %s. ¿Eliminarlo? El modelo de «Auto» no está instalado: el dictado en estos idiomas no funcionará hasta que lo descargues.",
		"S_LIB_DEL_AUTO": "El modelo «%s» %s. ¿Eliminarlo? «Auto» pasará a %s.",
		"S_LIB_DEL_LAST": "El modelo «%s» %s. ¿Eliminarlo? No hay otro modelo de reconocimiento en este equipo: el dictado no funcionará hasta que descargue uno.",
		"S_JUMP_BLOCK": "Pestaña «%s», bloque «%s»",
		"S_JUMP_CARD": "Pestaña «%s», tarjeta «%s»",
		"S_TERMS_PLATE": "Condiciones de uso ↗",
		"S_HF_CLEAR": "Borrar",
		"S_HF_HAVE": "instalado",
		"S_LANG_GET_OTHER": "Descargar otro modelo:",
		"S_LANG_NONE": "No hay modelos adecuados en este equipo.",
		"S_NOT_INST_SIZE": "no instalado · %s",
		"S_POST_FIND": "Buscar y descargar otro modelo:",
		"S_POST_DROP": "Eliminar uno que sobra:",
		"S_POST_NONE": "No hay modelo editor en este equipo.",
		"S_POST_FIND_ONE": "Buscar y descargar un modelo:",
		"S_RAM_ABOUT": "≈%s de memoria",
		"S_OVPOS_SCHEME_SUB": "haz clic en la pantalla: la barra se coloca ahí",
		"S_OVDRAG": "Arrástrala a donde quieras",
		"S_OVMON": "Pantalla",
		"S_OVMON_SUB": "en qué monitor mostrar la barra",
		"S_OVMON_CURSOR": "La pantalla con el cursor",
		"S_M_NEMOTRON": "escribe mientras hablas: el texto aparece en la barra en directo; 40 idiomas, puntúa por sí solo",
		"S_M_TINY": "el más pequeño y rápido, para equipos muy modestos; bastante menos preciso",
		"S_STATE_LOADED": "En memoria ahora mismo",
		"S_STATE_WEEK": "Esta semana",
		"S_ST_SUMMARY": "Resumen", "S_ST_OVERLAY": "Barra en pantalla", "S_ST_BEEP": "Señal sonora", "S_ST_AUTORUN": "Inicio con Windows", "S_ST_POST": "Posprocesado", "S_ST_LOCAL": "local", "S_ST_CHECKED": "comprobado %s", "S_ST_GB": "%s GB", "S_ST_MB": "%s MB", "S_ST_ON_M": "activado", "S_ST_OFF_M": "desactivado", "S_ST_MIC_OK": "la señal es buena", "S_ST_MIC_BAD": "el micrófono no responde", "S_ST_CHECK": "Comprobar", "S_ST_RECOG": "reconocido por %s", "S_ST_VER": "Versión %s", "S_ST_LATEST": "la última", "S_ST_OUTDATED": "desactualizada", "S_ST_UPD_OK": "tiene la última versión", "S_ST_UPD_DL": "Descargando la actualización…",
		"S_ST_QUICK": "Ajustes rápidos",
		"S_ST_MODELS": "Modelos",
		"S_ST_READY": "Listo para dictar",
		"S_ST_OFF": "Desactivado en la bandeja",
		"S_ST_OFF_SUB": "el atajo no hace nada hasta que lo vuelva a activar",
		"S_ST_ENABLE": "Activar",
		"S_ST_GOTO": "Abrir este ajuste en su pestaña",
		"S_NAV_STATS": "Estadísticas",
		"S_STATS_TODAY": "Hoy",
		"S_STATS_CARD_EMPTY": "Todavía no hay dictados. Aquí verás cuánto has dictado y cuánto tiempo has ahorrado.",
		"S_STATS_AT_WPM": "one:a %d palabra por minuto|other:a %d palabras por minuto",
		"S_STATS_SUMMARY": "Totales",
		"S_STATS_PERIOD": "Periodo",
		"S_STATS_PALL": "Todo el tiempo",
		"S_STATS_PW": "Semana",
		"S_STATS_PM": "Mes",
		"S_STATS_PQ": "Trimestre",
		"S_STATS_PH": "Semestre",
		"S_STATS_PY": "Año",
		"S_STATS_PCUSTOM": "Personalizado",
		"S_STATS_IN_W": "En la semana",
		"S_STATS_IN_M": "En el mes",
		"S_STATS_IN_Q": "En el trimestre",
		"S_STATS_IN_H": "En el semestre",
		"S_STATS_IN_Y": "En el año",
		"S_STATS_IN_ALL": "Todo el tiempo",
		"S_STATS_FROM": "desde",
		"S_STATS_TO": "hasta",
		"S_STATS_FROM_A": "Inicio del periodo",
		"S_STATS_TO_A": "Fin del periodo",
		"S_STATS_BYWEEK": "Por semanas",
		"S_STATS_BYMONTH": "Por meses",
		"S_STATS_BYWEEK_HINT": "Palabras por semana; la semana actual está resaltada",
		"S_STATS_CAL": "Elegir fecha",
		"S_STATS_CAL_PREV": "Mes anterior",
		"S_STATS_CAL_NEXT": "Mes siguiente",
		"S_STATS_CAL_TODAY": "Hoy",
		"S_STATS_WEEK_TIP": "Semana %s: %s",
		"S_STATS_F_COUNT": "Dictados",
		"S_STATS_F_WORDS": "Palabras",
		"S_STATS_F_SPEECH": "Minutos de voz",
		"S_STATS_F_SAVED": "Ahorrado",
		"S_STATS_PER": "one:≈ %d palabra cada uno|other:≈ %d palabras cada uno",
		"S_STATS_TODAY_N": "hoy %s",
		"S_STATS_WPM": "one:%d palabra por minuto|other:%d palabras por minuto",
		"S_STATS_WPM_LBL": "Si escribes",
		"S_STATS_WPM_SUB": "tiempo de escritura menos tiempo de voz",
		"S_STATS_WHY": "escribir %s − hablar %s",
		"S_STATS_WHY_NONE": "escribir %s no lleva más que hablar %s",
		"S_STATS_BYDAY": "Por días",
		"S_STATS_BYDAY_HINT": "Palabras por día; hoy está resaltado",
		"S_STATS_BYMONTH_HINT": "Palabras por mes; el mes actual está resaltado",
		"S_STATS_LANGS": "Idiomas",
		"S_STATS_LANGS_HINT": "Proporción de palabras en cada idioma",
		"S_STATS_APPS": "Programas",
		"S_STATS_APPS_HINT": "Dónde dictaste: proporción de palabras",
		"S_STATS_OTHER": "Otros",
		"S_STATS_SPEED": "Velocidad",
		"S_STATS_SPEED_HINT": "Cuánto tarda de media el texto después de soltar las teclas",
		"S_STATS_SUBS": "Subtítulos",
		"S_STATS_LISTENED": "Escuchado",
		"S_STATS_TRANSLATED": "Traducido",
		"S_STATS_TR_SHARE": "%s del tiempo",
		"S_STATS_PAIRS_HINT": "Traducción por par de idiomas",
		"S_STATS_PRIVACY": "Las estadísticas se guardan solo en este equipo: números por día, sin el texto de los dictados.",
		"S_STATS_RESET": "Restablecer estadísticas",
		"S_STATS_RESET_ASK": "¿Restablecer todas las estadísticas? Los números de todos los días se borrarán y no se podrán recuperar.",
		"S_MT_STATS": "Restablecer las estadísticas",
		"S_STATS_EMPTY_TITLE": "Todavía no hay dictados",
		"S_STATS_EMPTY_SUB": "Mantén pulsado el atajo y habla. Tras el primer dictado, aquí aparecerán las palabras por día, los idiomas, los programas y la velocidad de reconocimiento.",
		"S_STATS_WORDS": "one:%d palabra|other:%d palabras",
		"S_STATS_DICTS": "one:%d dictado|other:%d dictados",
		"S_STATS_SEC": "%s s",
		"S_STATS_H": "%s h",
		"S_STATS_M": "%s min",
		"S_STATS_HM": "%s h %s min",
		"S_ST_HOTKEY_GO": "Cambiar el atajo",
		"S_ST_UPD_LAST": "Versión %s — la última",
		"S_ST_UPD_HAVE": "Versión %s disponible",
		"S_ST_MEM": "%s GB libres de %s",
		"S_ST_MEM_SUB": "en memoria: %s · en disco: %s, %s GB",
		"S_ST_MEM_NONE": "nada",
		"S_ST_LANG": "Idioma del habla",
		"S_ST_ASR": "Reconocimiento",
		"S_ST_ON": "activado",
		"S_ST_OFF_W": "desactivado",
		"S_ST_ON_F": "activada",
		"S_ST_OFF_F": "desactivada",
		"S_ST_ACTIVE": "activa",
		"S_ST_IDLE": "no se inicia",
		"S_ST_DISK": "en disco, %s",
		"S_ST_AUTORUN_SUB": "la aplicación no se iniciará sola",
		"S_ST_OVERLAY_SUB": "visible al grabar",
		"S_REPL_LANG": "Idioma de la regla",
		"S_REPL_LANG_ALL": "todos los idiomas",
		"S_M_CANARY": "inglés, alemán, español, francés — y traduce entre ellos por sí solo",
		"S_M_QWEN3": "unos 30 idiomas, puntúa por sí solo; el más pesado y preciso del catálogo",
		"S_POSTAPI": "Servidor externo",
		"S_POST_HINT": "Corrige el texto reconocido según sus prompts: quita muletillas, arregla la puntuación, cambia el estilo. Apagado — el texto se inserta tal cual.",
		"S_POST_MODEL": "Modelo",
		"S_SRC_LOCAL": "Local",
		"S_SRC_USED": "en uso",
		"S_HF_GO": "Buscar",
		"S_POSTAPI_HINT": "Vacío por defecto — todo el posprocesado es local. Escriba una dirección y los prompts se ejecutan en un servidor externo: OpenAI, Groq, su propio vLLM — cualquiera con API compatible.",
		"S_POSTAPI_URL": "Dirección",
		"S_POSTAPI_URL_SUB": "vacío = el modelo local; ejemplo: https://api.openai.com/v1",
		"S_POSTAPI_MODEL": "Modelo",
		"S_POSTAPI_KEY": "Clave API",
		"S_POSTAPI_KEY_SET": "clave guardada (cifrada con Windows DPAPI)",
		"S_POSTAPI_KEY_NONE": "sin clave",
		"S_POSTAPI_SAVE": "Guardar clave",
		"S_POSTAPI_TIMEOUT": "Tiempo de espera", "S_SEC_SHORT": "s",
		"S_POSTAPI_WARN": "⚠ El texto reconocido de sus dictados irá a esta dirección. El audio nunca sale. La clave se guarda cifrada.",
		"S_POSTAPI_ASK": "¿Enviar el texto reconocido a %s? El audio se queda en este equipo, pero el texto saldrá.",
		"S_POSTAPI_BADGE": "servidor externo",
		"S_NOT_INSTALLED": "no instalado",
		"S_NAV_STATE": "Estado", "S_NAV_DICT": "Control y comportamiento", "S_NAV_MIC": "Micrófono", "S_NAV_MODELS": "Idiomas",
		"S_NAV_TEXT": "Reglas", "S_NAV_TR": "Traducción", "S_NAV_SYSTEM": "Sistema", "S_NAV_ABOUT": "Acerca de",
		"S_STATE_HINT": "mantén y habla — el texto aparece donde está el cursor",
		"S_STATE_PROC": "Posprocesado",
		"S_CHANGE_MODEL": "Cambiar", "S_PICK_MODEL": "Elegir", "S_STATE_GET": "Descargar",
		"S_RETRY": "Reintentar", "S_BERR_OPEN": "Abrir los ajustes del servidor",
		"S_STATE_LAST": "Último dictado", "S_STATE_COPY": "Copiar", "S_STATE_MEM": "Memoria",
		"S_STATE_MEM_SUB": "los modelos siguen cargados, la primera frase no espera",
		"S_HOTMODE":       "Modo", "S_HOTMODE_HOLD": "mantener", "S_HOTMODE_TOGGLE": "alternar",
		"S_SUB_HOTMODE": "mantén las teclas, o pulsa una vez para empezar y otra para parar",
		"S_SILENCE":     "Detener por silencio", "S_SILENCE_MS": "Pausa antes de detener, ms",
		"S_SUB_SILENCE": "modo «alternar»: cuando ya has hablado, una pausa termina la grabación como si pulsaras las teclas otra vez",
		"S_SUB_SILENCE_MS": "cuánto puedes estar en silencio; nunca se detiene antes de tus primeras palabras",
		"S_SUB_MINMS":   "ignora pulsaciones accidentales",
		"S_SUB_ENTER":   "envía el mensaje enseguida",
		"S_SUB_CLIP":    "las imágenes y los archivos vuelven tal como estaban",
		"S_SUB_TYPE":    "ayuda donde un campo no admite pegar",
		"S_SEC_OVERLAY": "Aviso en pantalla",
		"S_MIC_CHECK":   "Comprobar el micrófono", "S_MIC_CHECK_SUB": "tres segundos de grabación y un veredicto: nivel, saturación, si hay voz", "S_MIC_CHECKING": "Comprobando…",
		"S_MCHECK": "Comprobar los modelos instalados", "S_MCHECK_SUB": "compara los archivos con las sumas de referencia; un modelo dañado hay que eliminarlo y descargarlo de nuevo", "S_MCHECK_GO": "Comprobar", "S_MCHECK_RUN": "Comprobando…",
		"S_IDLE_UNLOAD": "Descargar los modelos en reposo",
		"S_IDLE_UNLOAD_SUB": "si durante el tiempo elegido no hubo dictado ni subtítulos, los modelos liberan la memoria; el siguiente dictado vuelve a cargar el modelo y el texto aparece unos segundos más tarde",
		"S_IDLE_NEVER": "no descargar",
		"S_IDLE_5": "a los 5 minutos",
		"S_IDLE_10": "a los 10 minutos",
		"S_IDLE_30": "a los 30 minutos",
		"S_IDLE_60": "a la hora",
		"S_HIST_INSERT": "Pegar",
		"S_MIC": "Micrófono", "S_MIC_DEFAULT": "Predeterminado del sistema", "S_MIC_REFRESH": "Actualizar la lista",
		"S_MIC_LEVEL": "Nivel de entrada", "S_MIC_QUIET": "silencio",
		"S_SUB_THREADS": "más hilos no siempre es más rápido — mídelo en tu equipo",
		"S_SEC_LLM":     "Modelo editor",
		"S_PUNCT":       "Puntuación y mayúsculas", "S_SUB_PUNCT": "de dónde salen la puntuación y las mayúsculas",
		"S_PUNCT_MODEL": "del modelo", "S_PUNCT_LLM": "del modelo editor", "S_PUNCT_OFF": "quitar",
		"S_SUB_DICT": "Diccionario", "S_SUB_PROMPTS": "Prompts",
		"S_SUB_TRTARGET": "el texto se traduce a él; el diálogo en la barra lo ofrece primero",
		"S_REMOTE_ABOUT": "Hay un servidor remoto configurado: el audio se envía allí y la promesa anterior no se cumple mientras esté activo.",
		"S_UPD":          "Actualizaciones", "S_UPD_CHECK": "Buscar actualizaciones", "S_UPD_AUTO": "Comprobar al iniciar",
		"S_SUB_UPD":  "la única petición de red aparte de la descarga de modelos",
		"S_UPD_NONE": "Tienes la última versión", "S_BADGE_MODELS": "Modelos instalados", "S_BADGE_MISS": "Falta descargar un modelo", "S_BADGE_SYSTEM": "Avisos que requieren atención", "S_BADGE_HIST": "Entradas en el historial", "S_LOG_OPEN": "Abrir el registro", "S_LOG": "Registro", "S_LOG_SUB": "todo lo que la aplicación escribe sobre sí misma", "S_UPD_AVAIL": "La versión %s está disponible.",
		"S_UPD_GO": "Actualizar", "S_UPD_ERR": "Fallo al comprobar", "S_UPD_DL": "Descargando la actualización…",
		"S_SEC_SERVICE": "Servicio", "S_SUB_AUTOSTART": "desactívalo si arrancas el servidor tú mismo",
		"S_SUB_PORT":    "el reconocedor se reinicia solo",
		"S_MODEL_READY": "Modelo descargado — elígelo para cambiar",
		"S_FIT_OK":      "cabe", "S_FIT_WARN": "justo", "S_FIT_BAD": "falta memoria", "S_RAM": "Memoria del equipo:",
		"S_HF_PH":       "Nombre del modelo — p. ej. qwen2.5 instruct",
		"S_NO_LLM":      "Todavía no hay modelos instalados — busca uno en el campo de búsqueda de abajo.",
		"S_NO_LLM_PROF": "Los prompts estarán disponibles en cuanto haya un modelo instalado — el bloque «Modelo» arriba en esta pestaña.",
		"S_UPDATED":     "Última actualización del modelo", "S_PROF_EDIT": "Editar", "S_PROF_CLOSE": "Plegar",
		"S_CONFIRM_DEL": "¿Eliminar el modelo «%s»? Se puede descargar de nuevo.", "S_FREE": "libre",
		"S_REMOTE_WARN":    "El audio se enviará a este servidor. El modo local está desactivado.",
		"S_REMOTE_ASK":     "El audio dejará de procesarse en este equipo y se enviará a %s. ¿Activar el modo remoto?",
		"S_REMOTE_BADGE":   "REMOTO",
		"S_OK":             "Sí", "S_CANCEL": "Cancelar", "S_DL_START": "Descargar", "S_DL_CANCEL": "Cancelar la descarga",
		"S_DL_ASK":    "El modelo «%s» no está descargado (%s). ¿Empezar la descarga?",
		"S_NOT_FOUND": "nada",   "S_AUTHOR_HTML": "<p style=\"font-size:15px;letter-spacing:2px\"><b>Vitalii Yemets</b></p>" +
			"<p>Autor y desarrollador de {app} — una herramienta de dictado local para Windows: la voz se convierte en texto justo en el cursor, sin nubes ni suscripciones.</p>" +
			"<p>El proyecto es abierto: el código, la compilación y las versiones están en GitHub.</p>" +
			"<ul>" +
			"<li>Repositorio: <span class=\"lnk\" onclick=\"appRepoLink()\">github.com/Vitalii-Yemets/holdtotype</span></li>" +
			"<li>Perfil del autor: <span class=\"lnk\" onclick=\"appAuthorLink()\">github.com/Vitalii-Yemets</span></li>" +
			"</ul>" +
			"<p>¿Has encontrado un fallo o tienes una idea? Abre un issue en el repositorio.</p>",
		"S_HELP_HTML": "<p class=\"wh\" id=\"s-what\">Qué es</p>" +
			"<p>Hablas y las palabras aparecen donde parpadea el cursor. Como si las hubieras escrito tú, solo que más rápido.</p>" +
			"<p class=\"hdim\">Funciona así. Haces clic en un campo donde normalmente escribes: un correo, un chat, un campo de búsqueda, un documento. Mantienes pulsadas dos teclas y dices una frase con tu voz de siempre. Las sueltas. Un segundo después, la frase está en el campo. No hace falta cambiar de ventana ni copiar nada: la aplicación funciona por encima de cualquier programa y espera sus teclas en segundo plano.</p>" +
			"<p class=\"hdim\">Todo lo calcula tu ordenador. Tu voz no se guarda: vive unos segundos en memoria, se convierte en texto y desaparece. La app solo sale a internet cuando descargas un modelo, el modelo de traducción o un paquete de idioma, buscas un modelo en Hugging Face y cuando comprueba si hay una versión nueva; esa comprobación se puede desactivar. Lo demás solo va por la red si tú mismo elegiste un servidor externo para el reconocimiento, el posprocesado o la traducción de subtítulos.</p>" +
			"<p class=\"hdim\">La palabra «modelo» aparecerá a menudo más abajo. Es simplemente un archivo que sabe entender el habla. Se descarga una vez y se queda en una carpeta junto a la aplicación; cuanto más grande es, mejor oye y más despacio trabaja. Los modelos se descargan, se quitan de la memoria y se eliminan en la pestaña «Modelos»; en las pestañas «Idiomas», «Posprocesado» y «Subtítulos y traducción» solo se eligen entre los instalados.</p>" +
			"<p class=\"wh\" id=\"s-flow\">Qué pasa cuando sueltas las teclas</p>" +
			"<div class=\"hflow\">" +
			"<span>grabación</span><em>→</em><span>reconocimiento</span><em>→</em><span>reemplazos</span><em>→</em><span>comandos</span><em>→</em><span>traducción</span><em>→</em><span>edición</span><em>→</em><span>inserción</span>" +
			"</div>" +
			"<p>Normalmente tarda uno o dos segundos, y no hace falta conocer los pasos. Pero si algún día el texto sale distinto de lo que esperabas, esta cadena te ayuda a ver qué paso lo cambió.</p>" +
			"<ul>" +
			"<li><b>Grabación.</b> Mientras mantienes las teclas, la aplicación escucha el micrófono. Ignora las pulsaciones demasiado cortas, para que una tecla rozada sin querer no empiece un dictado.</li>" +
			"<li><b>Reconocimiento.</b> La voz se convierte en letras. De eso se encarga un modelo. Para el ruso suele trabajar GigaAM; para el polaco, Parakeet; para la mayoría de los demás idiomas, Nemotron, y Whisper se ocupa de los idiomas restantes y de la traducción. Son solo nombres: no hace falta elegirlos a mano.</li>" +
			"<li><b>Reemplazos.</b> Tu lista personal de «lo oído → lo correcto». Si el modelo se empeña en escribir «git hub» en vez de «GitHub», lo corriges una vez y a partir de ahí se arregla solo.</li>" +
			"<li><b>Comandos.</b> Algunas frases funcionan como botones. Di «nueva línea» y el texto salta a una línea nueva, sin que esas palabras lleguen al campo.</li>" +
			"<li><b>Traducción.</b> Si la activaste, hablas en un idioma y el texto llega en otro.</li>" +
			"<li><b>Edición.</b> Un paso opcional. Un segundo modelo pule el texto: quita los «eh» y los «o sea», pone las comas y da a la redacción un tono formal.</li>" +
			"<li><b>Inserción.</b> El texto llega al campo. Lo que tenías en el portapapeles antes del dictado vuelve a su sitio.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Mientras ocurre todo esto, abajo en la pantalla se ve una barra estrecha con el nombre del paso actual. Así sabes de un vistazo que la aplicación está trabajando y no colgada.</p>" +
			"<p class=\"hdim\">Si los modelos se quitaron de la memoria, con un botón o tras un tiempo sin uso, la grabación empieza igualmente en cuanto pulsas, y el reconocimiento se hace en cuanto el modelo se carga: mientras tanto la barra muestra la carga, y el texto llega unos segundos más tarde de lo habitual.</p>" +
			"<p class=\"wh\" id=\"s-first\">El primer inicio</p>" +
			"<p>La primera vez que se abre, la aplicación te guía en tres pasos. Lleva un minuto, y después ya puedes dictar.</p>" +
			"<ul>" +
			"<li><b>En qué idioma vas a dictar.</b> La pregunta más importante: según tu respuesta, la aplicación elige por sí sola un modelo adecuado y lo descarga en segundo plano, y se ve el progreso. Si ese idioma no coincide con el de la ventana, ahí mismo aparece una fila para cambiar también el idioma de la interfaz.</li>" +
			"<li><b>Prueba.</b> El atajo de teclado (por defecto Ctrl y la tecla Windows; para cambiarlo, pulsa lo que te resulte cómodo mantener con una mano), el micrófono con un medidor de nivel en directo y un campo donde dictar una frase de prueba. Si el medidor no se mueve cuando hablas, está elegido el micrófono equivocado. El campo cobra vida en cuanto el modelo está listo.</li>" +
			"<li><b>Listo.</b> El interruptor «Iniciar con Windows», y el asistente termina.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Puedes saltarte cualquier paso y volver a él más tarde: todo está también en los ajustes. El modelo sigue descargándose en segundo plano aunque pases al siguiente paso o termines el asistente antes de que acabe. Si quieres repetir el asistente, abre la aplicación añadiendo <code>-wizard</code>. Después de una actualización no vuelve a aparecer.</p>" +
			"<p class=\"wh\" id=\"s-overlay\">La barra en la parte inferior de la pantalla</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hpill\"><span class=\"hdot\"></span><span>Hable…</span><span class=\"hbars\"><i style=\"height:6px\"></i><i style=\"height:13px\"></i><i style=\"height:9px\"></i><i style=\"height:16px\"></i><i style=\"height:7px\"></i><i style=\"height:12px\"></i></span><span>✕</span></div>" +
			"<div class=\"hcap\">así muestra la aplicación que te está oyendo</div>" +
			"</div>" +
			"<p>Mientras dictas, es lo único que se ve en la pantalla. La barra es pequeña, no captura el ratón y no estorba tu trabajo: simplemente te cuenta qué está pasando ahora mismo con tu frase.</p>" +
			"<ul>" +
			"<li><b>«Hable…»</b> Se está grabando. Las columnas de al lado suben y bajan al ritmo de tu voz. Si se quedan quietas, no se te oye, y no tiene sentido seguir hablando.</li>" +
			"<li><b>«Reconociendo…»</b> Soltaste las teclas y el modelo está trabajando. Suele tardar uno o dos segundos. El primer dictado después de abrir la aplicación tarda más: en ese momento el modelo se está cargando en la memoria.</li>" +
			"<li><b>«Traduciendo…»</b> Se está traduciendo.</li>" +
			"<li><b>«Editando: Cleanup (1/2)»</b> El segundo modelo está retocando el texto. Se ve qué instrucción se está aplicando y cuántas hay en total.</li>" +
			"<li><b>«Insertado: 128 caracteres»</b> Listo, el texto ya está en el campo. La barra se apaga sola al cabo de un par de segundos.</li>" +
			"<li><b>La cruz.</b> ¿Cambiaste de idea? Haz clic en ella en cualquier paso. La grabación se descarta y no llega nada al campo.</li>" +
			"</ul>" +
			"<p class=\"hdim\">La barra se puede desactivar, colocar en cualquier esquina, situar junto al cursor o simplemente arrastrar con el ratón adonde no moleste. Todo eso está en la pestaña «Control y comportamiento».</p>" +
			"<p class=\"wh\" id=\"s-state\">La pantalla «Estado»</p>" +
			"<p>Esta pantalla responde a una sola pregunta: ¿puedes dictar ahora mismo? Si no, te dice por qué y te da un botón que lleva adonde se arregla. El primer bloque es «Resumen»: si se puede dictar, los subtítulos, la versión, la memoria y las estadísticas. Cada salto en la ventana de ajustes, sea un botón, una flecha o una placa, abre la pestaña correcta y resalta durante un par de segundos el lugar al que lleva, igual que la búsqueda en los ajustes resalta lo que encuentra.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hcard\"><span class=\"hled\"></span><div class=\"ht\"><b>Listo para dictar</b><span>mantén y habla — el texto aparece donde está el cursor</span></div><span class=\"hkey\">ctrl</span><span style=\"color:var(--dim)\">+</span><span class=\"hkey\">win</span></div>" +
			"<div class=\"hcap\">el cuadrado verde significa que la aplicación está atenta a sus teclas</div>" +
			"</div>" +
			"<p>La tarjeta de arriba puede ser de tres tipos. <b>Verde</b>: todo va bien, con un recordatorio de las teclas al lado. <b>Amarilla</b>: desactivaste la aplicación desde su icono en la bandeja, junto al reloj, y las teclas no hacen nada hasta que pulses «Activar» ahí mismo, en la tarjeta. <b>Roja</b>: los ajustes se contradicen. Está elegido el reconocimiento en otro ordenador, pero no se ha indicado ninguna dirección. En la tarjeta roja, el botón «Abrir los ajustes del servidor» lleva a la elección del servidor en la pestaña «Sistema».</p>" +
			"<p>Debajo está lo que normalmente se mira de pasada:</p>" +
			"<ul>" +
			"<li><b>Subtítulos.</b> La tarjeta justo debajo de la primera: si los subtítulos están apagados, cargando su modelo, en marcha o reiniciándose, con el modelo y cómo llega el texto, su atajo si hay uno, un botón que los inicia o los detiene y una flecha a la pestaña «Subtítulos y traducción». Debajo están los interruptores «Traducción» y «Guardar la transcripción» y tres pequeñas tarjetas de disposición, los mismos que en la pestaña «Subtítulos y traducción»: en dos filas, en dos columnas o solo traducción. Mientras el interruptor «Guardar la transcripción» está activado, lo que se oye y su traducción se escriben en archivos de texto. Actúa al momento, incluso con los subtítulos en marcha. El botón «Iniciar manualmente» inicia los subtítulos desde aquí mismo; si no tienen atajo propio, en su lugar está el botón «Asignar…», que lo asigna. Cuando los subtítulos escuchan programas elegidos o también el micrófono, la línea bajo el título los nombra —«escuchan Zoom Meetings y el micrófono»— y, cuando ninguno de los programas elegidos reproduce sonido, dice a qué esperan los subtítulos.</li>" +
			"<li><b>Versión.</b> El número de versión y el botón «Comprobar», que pregunta si ha salido una versión más nueva. Si es así, la app lo dice aquí mismo.</li>" +
			"<li><b>Memoria.</b> Cuánta queda libre, qué modelo está cargado en ella ahora y cuánto ocupan todos los modelos en el disco. El botón «Liberar» vacía la memoria al momento, por ejemplo antes de un juego exigente. El siguiente dictado no se pierde: la grabación empieza al momento, el modelo se carga mientras tanto y el texto aparece unos segundos más tarde.</li>" +
			"<li><b>Estadísticas.</b> La tarjeta bajo la versión y la memoria: cuántas palabras y dictados hoy y en el periodo elegido, cuánto tiempo ha ahorrado ese periodo a tu velocidad de escritura y, bajo los números, barras de palabras del periodo. El periodo se elige con los botones de la cabecera de la tarjeta: «Semana», «Mes», «Trimestre», «Semestre», «Año», «Todo el tiempo» y «Personalizado»; es la misma elección que en la pestaña «Estadísticas» y el programa la recuerda. «Personalizado» abre la pestaña, donde se fijan las fechas. Antes del primer dictado tiene una sola línea que dice qué aparecerá ahí. La flecha abre la pestaña «Estadísticas».</li>" +
			"<li><b>Ajustes rápidos.</b> Cinco tarjetas con lo más usado: micrófono, idioma, barra, sonido e inicio con Windows. Muestran cómo está configurado ahora, y la flecha lleva a la pestaña donde se cambia. Aquí no hay interruptores a propósito, para que nada se toque sin querer.</li>" +
			"<li><b>Modelos.</b> Qué está instalado, qué funciona ahora mismo, de qué idiomas se encarga cada uno y qué está simplemente guardado en el disco.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-system\">La pestaña «Sistema»</p>" +
			"<p>El aspecto de la aplicación, su relación con Windows y algunos botones de servicio. En el día a día se entra aquí más o menos una vez al año.</p>" +
			"<p class=\"hsub\">Cómo se ve la aplicación</p>" +
			"<p>Tres filas: idioma de la interfaz, diseño y color. No influyen en absoluto en el funcionamiento.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Idioma de la interfaz</td><td>El idioma de la ventana de ajustes y de los textos de la barra. No tiene nada que ver con el idioma de dictado: la ventana puede estar en español mientras dictas en inglés.</td></tr>" +
			"<tr><td>Diseño</td><td>El aspecto general. Hay siete: «Editor» (por defecto: gris oscuro con azul), «Fluent» (como la Configuración de Windows 11), «Estudio» (grafito con naranja, casi sin esquinas redondeadas), «Suave» (lila claro, redondeado), «Documento» (papel con azul), «Neón» (violeta con un degradado de rosa a turquesa) y «Terminal» (letras verdes sobre negro, corchetes alrededor de los botones). Los siete usan la misma tipografía, IBM Plex Mono. Se elige con una tarjeta: cada una muestra una ventana pequeña en ese diseño y su nombre, y la ventana de ajustes cambia al momento.</td></tr>" +
			"<tr><td>Color</td><td>Un tono solo para «Terminal»: verde, ámbar, azul, rosa. La barra y el icono de la bandeja toman el mismo color. Los demás diseños tienen sus propios colores, y la fila se oculta.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Inicio y actualizaciones</p>" +
			"<p>Aquí decides si la aplicación arranca con el sistema y si está pendiente de las versiones nuevas.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Iniciar con Windows</td><td>La aplicación se abre al iniciar sesión y espera tus teclas. Es una entrada normal en la lista de inicio, igual que la que podrías añadir tú mismo.</td></tr>" +
			"<tr><td>Comprobar al iniciar</td><td>Una vez, al arrancar, la aplicación pregunta si ha salido una versión más nueva. Aparte de descargar modelos, nunca se conecta a internet. Si lo desactivas, tendrás que enterarte tú de las versiones nuevas.</td></tr>" +
			"<tr><td>Actualizaciones</td><td>El botón «Buscar actualizaciones» comprueba ahora mismo. Si hay una versión más nueva, la app la descarga y la instala encima: los ajustes, los modelos y el historial siguen en su sitio.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Servicio</p>" +
			"<p>Tres botones para cuando algo ha salido mal.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Registro</td><td>El botón «Abrir el registro» abre el archivo donde la app anota lo que ha hecho: qué modelo arrancó, cuánto tardó el reconocimiento, cuándo se descargaron modelos, dónde ocurrió un error. La causa suele estar escrita con palabras, no con códigos. El archivo no crece sin fin: lo antiguo deja sitio a lo nuevo.</td></tr>" +
			"<tr><td>Releer config.json</td><td>Todos los ajustes están en un solo archivo de texto junto a la aplicación. Si lo editaste a mano o lo trajiste de otro ordenador, este botón recoge los cambios sin reiniciar.</td></tr>" +
			"<tr><td>Restablecer los ajustes</td><td>Lo deja todo como recién instalado. Los modelos descargados y el historial se quedan donde están: solo se borran los ajustes.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Servidor de reconocimiento</p>" +
			"<p>El habla la procesa un pequeño programa aparte. Normalmente está junto a la aplicación, arranca solo y no tienes que preocuparte por él. Pero también puede estar en otro ordenador: por ejemplo, en el de casa, que tiene una tarjeta gráfica potente, mientras tú dictas desde un portátil ligero. Se elige con la marca de una tarjeta.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"srccard on\"><h3 class=\"srchead\"><span class=\"hpick on\"></span>En este ordenador</h3><div class=\"sum\"><div class=\"sumrow\"><span class=\"sumk\">hilos de CPU</span><span class=\"sumv\">4</span></div><div class=\"sumrow\"><span class=\"sumk\">inicio automático</span><span class=\"sumv\">activado</span></div><div class=\"sumrow\"><span class=\"sumk\">puerto</span><span class=\"sumv\">8910</span></div><div class=\"sumrow\"><span class=\"sumk\">archivo</span><span class=\"sumv off\">whisper-server.exe junto a la aplicación</span></div></div><div class=\"acts\"><button type=\"button\" class=\"mini\" tabindex=\"-1\">Editar</button></div></div>" +
			"<div class=\"hcap\">la tarjeta elegida está resaltada</div>" +
			"</div>" +
			"<p>El botón «Editar» abre una ventana con cuatro ajustes. Todos vienen con valores por defecto, y casi siempre puedes dejarlos como están.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Hilos de CPU</td><td>Cuántos núcleos del procesador dedicar al reconocimiento. Más núcleos es más rápido, pero solo hasta cierto punto: a partir de ahí no se gana nada y los demás programas empiezan a ir lentos.</td></tr>" +
			"<tr><td>Iniciar whisper-server automáticamente</td><td>La aplicación arranca el reconocedor por su cuenta. Solo hay un motivo para desactivarlo: lo arrancas tú a mano y no quieres que la aplicación intervenga.</td></tr>" +
			"<tr><td>Puerto</td><td>El número por el que la aplicación habla con el reconocedor dentro de tu propio ordenador. Desde fuera no se ve. Cámbialo solo si otro programa ha ocupado ese número.</td></tr>" +
			"<tr><td>Ruta de whisper-server</td><td>Dónde está el reconocedor. Se rellena solo. Escribe la tuya solo si lo pusiste a propósito en otro sitio: si no, en cuanto muevas la carpeta, el dictado dejará de arrancar.</td></tr>" +
			"</table>" +
			"<p>La segunda tarjeta tiene un solo ajuste: la dirección del ordenador en la red, por ejemplo <code>http://192.168.1.50:8080</code>. Ten en cuenta que, en este caso, tu voz grabada va a esa máquina y, con una dirección normal, viaja sin cifrar. En una red doméstica no pasa nada, pero por internet es mejor no trabajar así. El botón «Probar la conexión» de esta tarjeta comprueba que el otro ordenador responde.</p>" +
			"<div class=\"hbad\">Si está elegido «En otro ordenador» pero no se ha escrito la dirección, y tu idioma lo reconoce Whisper, el dictado no funcionará. La aplicación te lo dice con una tarjeta roja en «Estado», una marca roja junto a «Sistema» y una línea en la parte inferior de la ventana.</div>" +
			"<p class=\"wh\" id=\"s-library\">La pestaña «Modelos»</p>" +
			"<p>Aquí están todos los modelos de la aplicación: los que ya están en el ordenador y los que se pueden descargar. En las demás pestañas solo se elige un modelo entre los instalados.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Modelos instalados</td><td>Cada modelo es una fila: el nombre, para qué se usa ahora, precisión y velocidad, el tamaño. Un modelo que está en memoria lleva la placa «en memoria» y un icono de descarga: en un modelo de reconocimiento descarga el reconocimiento, en un modelo editor solo ese modelo. La cruz elimina un modelo, pero antes la app pregunta, y la pregunta dice qué pasará después. Un modelo que no se usa en ningún sitio simplemente se elimina. Los idiomas que llevaba un modelo pasan al modelo de «Auto»; si ese no está en el ordenador, la pregunta avisa de que el dictado en esos idiomas no funcionará hasta que lo descargues. Si se elimina el propio modelo de «Auto», «Auto» pasa a otro modelo instalado, y si no hay ninguno, el dictado no funcionará hasta que descargues uno nuevo. Un modelo sin uso muestra una placa que lleva a donde se activa.</td></tr>" +
			"<tr><td>Modelos para descargar</td><td>Modelos de reconocimiento para el dictado y los subtítulos, modelos de traducción de subtítulos y el modelo Horizon Punctuation Small, que encuentra el final de la frase para «Traducir frases enteras». Un modelo de traducción muestra cuánta memoria de la tarjeta gráfica ocupa y si cabe en la tuya; el que no cabe no se puede descargar. La placa «Condiciones de uso» abre las condiciones de ese mismo modelo. La flecha descarga un modelo, la cruz cancela la descarga; un modelo descargado pasa a «Modelos instalados».</td></tr>" +
			"<tr><td>Búsqueda en Hugging Face</td><td>Modelos editores para el posprocesado. Escribe un nombre y pulsa Enter o la lupa; la cruz borra la búsqueda. Un modelo descargado aparece entre los instalados, y se activa en la pestaña «Posprocesado».</td></tr>" +
			"<tr><td>Modelo propio</td><td>Si tienes un modelo de reconocimiento propio, ponlo en la carpeta de modelos y reinicia la app: aparecerá en las listas de los idiomas que entiende. El botón «Abrir la carpeta» abre la carpeta de modelos; el bloque muestra también qué archivos necesitan Whisper y sherpa-onnx.</td></tr>" +
			"<tr><td>Descargar los modelos en reposo</td><td>Si durante el tiempo elegido —5, 10 o 30 minutos o una hora— no hubo dictado ni subtítulos, el programa descarga de la memoria todos los modelos cargados: el de reconocimiento y el modelo editor. Es lo mismo que el botón «Liberar» en «Estado»: el siguiente dictado se graba al momento, el modelo se carga mientras tanto y el texto aparece unos segundos más tarde. De forma predeterminada, los modelos siguen cargados.</td></tr>" +
			"<tr><td>Comprobar los modelos instalados</td><td>Compara los archivos descargados con las sumas de referencia. Sirve si la conexión se cortó durante una descarga; un modelo dañado hay que borrarlo y descargarlo de nuevo.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-mic\">La pestaña «Micrófono»</p>" +
			"<p>Más de la mitad de los dictados fallidos no se deben al modelo ni a los ajustes, sino al micrófono: se está escuchando el que no es o apenas se te oye. En esta pestaña está todo lo necesario para comprobarlo en medio minuto.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Micrófono</td><td>Qué dispositivo escuchar. La opción «Predeterminado del sistema» significa «el que esté elegido en Windows», algo cómodo si unas veces usas auriculares y otras no: la aplicación sigue al sistema por su cuenta.</td></tr>" +
			"<tr><td>Actualizar la lista</td><td>Hace falta si conectaste unos auriculares después de abrir la aplicación: la lista se vuelve a leer.</td></tr>" +
			"<tr><td>Nivel de entrada</td><td>Un medidor en directo. Di algo: las columnas tienen que moverse claramente. Si no se mueven, el micrófono está silenciado en Windows o está elegido el que no es.</td></tr>" +
			"<tr><td>Comprobar el micrófono</td><td>Tres segundos de grabación y un veredicto con palabras sencillas: si el volumen es suficiente, si hay saturación (cuando el sonido «cruje» porque el micrófono está demasiado cerca) y si de verdad se oye voz. Se inicia con el botón «Prueba».</td></tr>" +
			"<tr><td>Señales sonoras</td><td>Un sonido corto al empezar y al terminar la grabación. Es especialmente útil si desactivaste la barra: así al menos oyes que la grabación ha empezado.</td></tr>" +
			"<tr><td>Sonido de señal</td><td>Qué sonido exactamente: voz de Windows, campanilla, marimba y algunos más. El botón de al lado reproduce el elegido, para que no tengas que adivinarlo por el nombre.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-hist\">La pestaña «Historial»</p>" +
			"<p>El historial es la lista de lo que has dictado. Solo el texto: la voz no se guarda nunca, en ningún sitio. Por defecto está desactivado, y es a propósito: en los dictados suele haber cosas personales.</p>" +
			"<p>Merece la pena activarlo si alguna vez te ha pasado algo así: pegaste un texto en la ventana equivocada y se perdió; necesitas repetir una frase larga; quieres encontrar lo que dictaste ayer y enviarlo otra vez.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Cuánto tiempo guardar</label><span class=\"hnum\"><span class=\"hfld\">7</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span><span class=\"hfld\">días</span></div>" +
			"<div class=\"hrow\"><label>Cuántas entradas guardar</label><span class=\"hnum\"><span class=\"hfld\">200</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span></div>" +
			"<div class=\"hcap\">el plazo se puede fijar en minutos, horas o días, con cualquier número</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Guardar el historial de dictados</td><td>El interruptor principal. Si lo desactivas, dejan de aparecer entradas nuevas y las antiguas se borran.</td></tr>" +
			"<tr><td>Cuánto tiempo guardar</td><td>Cuánto tarda una entrada en desaparecer sola. Puedes poner cinco minutos si el historial solo te sirve por si un texto se pega donde no debía, o treinta días.</td></tr>" +
			"<tr><td>Cuántas entradas guardar</td><td>Un segundo límite, por cantidad. Funciona junto con el primero: manda el que se alcance antes. Con «7 días y no más de 50», la entrada número cincuenta y uno desplaza a la más antigua, aunque todavía no haya pasado la semana.</td></tr>" +
			"<tr><td>No registrar nunca desde estos programas</td><td>Una lista de excepciones. Lo que dictes en estas ventanas (el banco, un gestor de contraseñas, el chat del trabajo) no entra en el historial, y el dictado funciona como siempre. Puedes elegir el programa en la lista de ventanas abiertas, sin buscar el nombre de su archivo. El botón «Añadir un programa» abre una ventana: escribe el nombre del programa, por ejemplo keepass.exe, o elígelo entre los que están abiertos ahora.</td></tr>" +
			"</table>" +
			"<p>Con cada entrada puedes hacer cuatro cosas. <b>Copiar</b>: el texto va al portapapeles. <b>Pegar</b>: la aplicación te pide que le indiques dónde. Haz clic en el campo que quieras, en cualquier programa, y el texto aparece ahí. <b>Borrar</b>: quita esa entrada. <b>Buscar</b>: busca tanto en el texto como en el nombre del programa. El botón «Vaciar» lo borra todo de una vez, y por eso pide confirmación.</p>" +
			"<p class=\"hdim\">A la derecha de cada entrada pone cuándo desaparecerá, por ejemplo «hasta 7 sept», y el último día ese aviso se vuelve amarillo.</p>" +
			"<p class=\"wh\" id=\"s-dict\">La pestaña «Control y comportamiento»</p>" +
			"<p>Cómo empieza el dictado y cómo llega el texto al campo. Se entra aquí cuando algo no funciona como te gustaría: las teclas son incómodas, el texto no aparece, Enter se pulsa solo.</p>" +
			"<p class=\"hsub\">Teclas</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Atajo de teclado</td><td>Pulsa «Cambiar…» y mantén la combinación que te resulte cómoda. La aplicación captura esa combinación en todo el sistema, así que no elijas una que ya esté ocupada, como Ctrl+C. Las combinaciones con la tecla Windows son las que menos suelen estar ocupadas. Un idioma también puede tener su propio atajo, que se asigna en la pestaña «Idiomas».</td></tr>" +
			"<tr><td>Modo</td><td>Con «mantener», graba mientras tienes pulsadas las teclas: las sueltas y la frase pasa a procesarse. Con «alternar», la primera pulsación empieza la grabación y la segunda la detiene. El segundo modo va bien para monólogos largos, cuando la mano se cansa de mantener las teclas.</td></tr>" +
			"<tr><td>Detener por silencio</td><td>Solo en el modo «alternar». Cuando ya has dicho algo, una pausa tan larga como la fijada en «Pausa antes de detener, ms» termina la grabación por sí sola, como si pulsaras el atajo otra vez, y la barra muestra «Detenido por silencio». Nunca se detiene antes de tus primeras palabras, así que tras pulsar puedes ordenar tus ideas con calma; si no dices nada, el límite «Grab. máx, s» la termina igualmente. Con «Pulsar Enter tras insertar (envío auto)» activado, una pausa envía el mensaje, así que elige una pausa más larga.</td></tr>" +
			"<tr><td>Grab. mín, ms</td><td>Por debajo de qué duración una pulsación cuenta como accidental. Si rozas las teclas una fracción de segundo, la aplicación no hace nada en vez de insertar un trozo de palabra.</td></tr>" +
			"<tr><td>Grab. máx, s</td><td>Una protección contra una tecla olvidada: la grabación se corta sola en vez de seguir grabando a la nada durante media hora.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Cómo se inserta el texto</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Pulsar Enter tras insertar (envío auto)</td><td>El texto no solo se inserta, sino que se envía al momento: el mensaje sale, la búsqueda se lanza. En una aplicación de mensajería te ahorra un gesto; en un correo o un documento, casi seguro que estorba.</td></tr>" +
			"<tr><td>Restaurar portapapeles tras insertar</td><td>La inserción pasa por el portapapeles, y la aplicación vuelve a dejar ahí lo que había: una imagen, un archivo, un trozo de texto copiado. Déjalo activado si copias cosas a menudo y no quieres perderlas.</td></tr>" +
			"<tr><td>Escritura carácter a carácter</td><td>En lugar de pegar el texto de una vez, la aplicación lo teclea como si escribieras tú. Es más lento, pero te saca del apuro donde no se permite pegar desde el portapapeles: algunos formularios de bancos, terminales, programas antiguos.</td></tr>" +
			"<tr><td>Retraso antes de insertar</td><td>Una pequeña pausa antes de entregar el texto a la ventana. Rara vez hace falta: a veces el programa no llega a tiempo a recibir el texto y se pierde el principio de la frase.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Aviso en pantalla</p>" +
			"<p>Aquí decides si mostrar la barra y dónde exactamente.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Mostrar la barra</td><td>Desactívala si te molesta o si te bastan las señales sonoras.</td></tr>" +
			"<tr><td>Dónde mostrar la barra</td><td>Un esquema de la pantalla con nueve posiciones: haz clic en la esquina donde la barra no vaya a molestar.</td></tr>" +
			"<tr><td>En el cursor</td><td>La barra aparece junto al lugar donde estás dictando. Si el programa no indica dónde está el cursor, aparece junto al puntero del ratón.</td></tr>" +
			"<tr><td>Sitio propio</td><td>Puedes simplemente arrastrar la barra con el ratón, y recordará el sitio.</td></tr>" +
			"<tr><td>Pantalla</td><td>En qué monitor mostrarla, si tienes varios.</td></tr>" +
			"<tr><td>Mostrar el texto reconocido</td><td>Después de insertar, la barra muestra la propia frase en lugar del número de caracteres. Es cómodo para comprobarla, pero cualquiera que mire tu pantalla verá también la frase.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-models\">La pestaña «Idiomas»</p>" +
			"<p>Aquí dices en qué idioma vas a dictar, y la aplicación decide con qué reconocerlo. Hay varios modelos: unos son rápidos, otros precisos, otros conocen idiomas poco comunes.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Idioma del habla</td><td>El idioma en el que hablas. Si hablas varios, elige «Auto»: el modelo lo averigua solo, aunque algo más despacio y con algo menos de precisión que cuando el idioma se indica directamente.</td></tr>" +
			"<tr><td>Qué modelo para qué idioma</td><td>Haz clic en un idioma y se despliega la lista de modelos instalados que lo conocen, con una nota de velocidad y de precisión y la memoria que necesitan. Si el modelo recomendado aún no está descargado, aparece el último: actívalo y la aplicación te ofrecerá descargarlo. Los demás modelos se descargan en la pestaña «Modelos». Así, un idioma puede quedarse con un modelo rápido mientras otro recibe uno preciso. La fila aparte «Auto» es común: su modelo sirve a todos los idiomas que no tienen uno propio, y esos idiomas aparecen en gris en la lista. También es el que averigua qué idioma se habla cuando no está fijado el idioma del habla.</td></tr>" +
			"<tr><td>Atajo propio</td><td>Dentro de un idioma desplegado hay sitio para su propia combinación de teclas. Manténgala pulsada y el dictado se hace en ese idioma con su modelo, sus reemplazos y sus reglas, diga lo que diga el idioma del habla; el atajo principal conserva el idioma elegido arriba. Así se dicta en inglés con una combinación y en el idioma propio con otra, sin abrir los ajustes. Mientras graba, la barra muestra el código del idioma. Una combinación no puede repetir la principal ni la de otro idioma.</td></tr>" +
			"</table>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Ruso<span class=\"hs\">GigaAM v3 · precisión 5 de 5 · velocidad 5 de 5 · 232 MB</span></label><span class=\"hchip\"><i></i>activa</span></div>" +
			"<div class=\"hrow\"><label>Inglés<span class=\"hs\">como la detección automática · Nemotron 3.5</span></label><button class=\"hbtn\">Elegir</button></div>" +
			"<div class=\"hcap\">se ve qué modelo se encarga de cada idioma y lo que cuesta en velocidad y en espacio en disco</div>" +
			"</div>" +
			"<p class=\"hsub\">Traducción</p>" +
			"<p>Algunos modelos no solo saben transcribir lo que dices, sino también traducirlo al momento: hablas en un idioma y el texto llega al campo en otro. Quien traduce es Whisper: al inglés, con su propia función de traducción; a los demás idiomas, indicándole el idioma de salida como si fuera el idioma del habla; entre idiomas muy alejados la calidad es irregular. Si el modelo elegido no sabe traducir, junto al interruptor aparece una línea naranja: si Whisper está instalado, la barra ofrecerá traducir con él; si no, el texto se quedará en el idioma del habla.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Cambiar el idioma de salida del texto</td><td>Activa la traducción.</td></tr>" +
			"<tr><td>Idioma de salida del texto por defecto</td><td>A qué idioma traducir si no elegiste otro durante el propio dictado.</td></tr>" +
			"<tr><td>Preguntar el idioma de salida del texto</td><td>Puedes no preguntar y traducir siempre al idioma por defecto. Puedes preguntar cada vez: después del dictado, en la barra aparecen botones con idiomas. O puedes preguntar con tiempo límite: los mismos botones, pero si no pulsas ninguno a tiempo, se usa el idioma por defecto. La fila «Tiempo, s» es cuántos segundos espera la barra una elección antes de tomar el idioma predeterminado.</td></tr>" +
			"<tr><td>Idiomas del diálogo</td><td>Qué idiomas ofrecer como esos botones. Deja los dos o tres que de verdad usas; si no, elegir llevará más tiempo que hablar.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-rules\">La pestaña «Reglas»</p>" +
			"<p>Tres listas que corrigen el texto automáticamente, antes incluso de que llegue a la ventana. Las tres son opcionales: la aplicación funciona perfectamente sin ellas.</p>" +
			"<p class=\"hsub\">Puntuación y mayúsculas</p>" +
			"<p>De dónde salen los puntos, las comas y las mayúsculas del texto. Hay tres opciones: <b>del modelo</b> (el modelo los pone tal como los oyó; rápido y normalmente suficiente), <b>del modelo editor</b> (un segundo modelo añade los signos; queda más cuidado, pero cada dictado tarda unos segundos más) y <b>quitar</b> (el texto sale seguido, sin signos; rara vez hace falta, por ejemplo para un campo de búsqueda).</p>" +
			"<p class=\"hsub\">Diccionario</p>" +
			"<p>Una lista de palabras que el modelo no suele conocer: apellidos, nombres de empresas, términos profesionales. No es una orden de «escríbelo así», sino una pista: cuando oye algo parecido, el modelo tiende a elegir tu versión.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hchips\"><span class=\"hchip\">GitHub</span><span class=\"hchip\">Docker</span><span class=\"hchip\">Kubernetes</span><span class=\"hchip\">HoldToType</span></div>" +
			"<div class=\"hcap\">las palabras se añaden de una en una y viven como tarjetas separadas</div>" +
			"</div>" +
			"<p class=\"hdim\">El diccionario solo lo leen los modelos Whisper. Nemotron, Parakeet, GigaAM y los demás modelos no aceptan pistas de ningún tipo: para ellos, la herramienta es la lista de reemplazos de más abajo. El conjunto de palabras por defecto cambia con el idioma hasta que escribas el tuyo.</p>" +
			"<p class=\"hsub\">Reemplazos tras el reconocimiento</p>" +
			"<p>También es una lista de palabras, pero funciona de otra manera: ya no es una pista, sino una garantía. Lo que aparezca a la izquierda se convertirá en lo de la derecha. Cada reemplazo tiene tres ajustes: <b>Solo palabras completas</b> (así «sol» no tocará «soldado», que normalmente es lo que quieres), <b>Distinguir mayúsculas y minúsculas</b> (así «León» y «león» cuentan como palabras distintas) e <b>Idioma de la regla</b> (el reemplazo solo actúa cuando dictas en ese idioma).</p>" +
			"<p class=\"hsub\">Comandos de voz</p>" +
			"<p>Frases que no entran en el texto, sino que ejecutan una acción. El salto de línea, el nuevo párrafo y tu propio texto se buscan como palabras completas en cualquier lugar de la frase. La cancelación y los comandos de forma solo actúan al final del dictado, y el borrado solo si se dice solo. Un comando de forma dicho solo se aplica al dictado siguiente, y la barra muestra «Siguiente frase: …».</p>" +
			"<ul>" +
			"<li><b>«nueva línea»</b>: saltar a la línea siguiente;</li>" +
			"<li><b>«nuevo párrafo»</b>: dejar una línea en blanco entre párrafos;</li>" +
			"<li><b>«cancelar»</b>: descartar la frase y no insertar nada;</li>" +
			"<li><b>«borra eso»</b>: borrar lo último que insertó el programa;</li>" +
			"<li><b>«como título»</b>: poner un signo delante de la frase, # por defecto, y una línea en blanco después;</li>" +
			"<li><b>«como lista»</b>: dividir la frase por las comas, los puntos y coma y la palabra «y» en líneas que empiezan con un guion;</li>" +
			"<li><b>«con mayúscula»</b>: empezar la frase con mayúscula;</li>" +
			"<li><b>«entre comillas»</b>: poner la frase entre comillas;</li>" +
			"<li><b>«sin punto»</b>: quitar el punto final;</li>" +
			"<li><b>tu propio comando</b>: insertar un texto preparado, como una firma, una dirección o una respuesta habitual.</li>" +
			"</ul>" +
			"<p>El borrado solo quita lo último que insertó el propio programa, y solo si desde entonces no has escrito ni hecho clic, la ventana es la misma, el texto no tenía saltos de línea, no se envió con Enter y no han pasado más de cinco minutos. El texto que ya estaba en la ventana nunca se toca.</p>" +
			"<p class=\"hdim\">El botón «Añadir una palabra» abre un campo donde se pueden escribir varias palabras a la vez, separadas por comas; las que ya están en el diccionario se omiten. «Añadir un reemplazo» abre una ventana donde se escribe lo que se oye y lo que debe salir, y se eligen los tres interruptores. «Añadir un comando» abre una ventana con la frase, una acción de una lista y, para un comando propio, el texto que insertará.</p>" +
			"<p class=\"wh\" id=\"s-post\">La pestaña «Posprocesado»</p>" +
			"<p>El posprocesado es un segundo modelo que reescribe el texto reconocido según tu instrucción. Por ejemplo: «quita las muletillas y las repeticiones», «convierte esto en un correo formal», «ponlo en forma de lista». La instrucción se escribe con palabras normales y se llama prompt.</p>" +
			"<p>Por defecto está desactivado, y este es el motivo: es el único paso que ralentiza claramente el dictado. En lugar de uno o dos segundos, la inserción tardará varios, y en un equipo poco potente, hasta diez.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Activar el posprocesado</td><td>El interruptor principal. Mientras está desactivado, el resto de la pestaña no funciona y el texto se inserta tal como se reconoció.</td></tr>" +
			"<tr><td>Modelo · Local</td><td>Un editor que funciona en tu ordenador. No sale nada de él, pero necesita memoria: estos modelos pesan 1 GB o más. El modelo se elige de una lista de los instalados; buscar y descargar otro, o eliminar uno que sobra, se hace en la pestaña «Modelos».</td></tr>" +
			"<tr><td>Modelo · Servidor externo</td><td>En lugar de tu propio modelo, el texto se envía a un servicio externo: OpenAI, Groq o tu propio servidor. Es más rápido y más listo, pero el texto sale de tu ordenador. La clave de acceso se guarda cifrada, y el botón «Probar la conexión» comprueba que la dirección y la clave funcionan. El botón «Configurar» abre una ventana con la dirección, el modelo y la clave, y «Borrar» los borra.</td></tr>" +
			"<tr><td>Prompts</td><td>Tus instrucciones para el editor. Los marcados se aplican uno tras otro, de arriba abajo: primero, por ejemplo, la limpieza y luego el estilo formal. Si no hay nada marcado, el posprocesado no hace nada, y la aplicación te avisa con una línea amarilla. El botón «Añadir» abre una ventana donde se escriben el nombre de un prompt nuevo y su texto.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">La voz nunca va a un servidor externo, solo el texto reconocido. Pero ese texto sí sale, así que actívalo con conocimiento de causa.</div>" +
			"<p>Cada prompt tiene un <b>nombre</b> (con él aparece en la barra mientras trabaja), el <b>texto de la instrucción</b> con palabras normales, un <b>atajo propio</b> opcional (al dictar con él, la frase pasa solo por este prompt, sin los demás) y una <b>prueba</b>: un campo donde puedes escribir una frase y ver qué sale, sin dictar nada.</p>" +
			"<p class=\"wh\" id=\"s-subs\">La pestaña «Subtítulos y traducción»</p>" +
			"<p>Los subtítulos transcriben lo que suena en el ordenador —una llamada, un vídeo, una clase— y muestran las palabras en una ventana pequeña que se queda encima de las demás. Es el mismo reconocimiento que el del dictado, solo que el sonido sale de los altavoces y no del micrófono, y el dictado sigue funcionando mientras hay subtítulos. Los sonidos de la propia aplicación no se transcriben.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"lays\"><div class=\"srccard lay on\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"188.50\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"91.83\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"2.92\" y=\"38.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"116.50\" y=\"36.50\" width=\"18\" height=\"4\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick on\"></span>en dos filas</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"107.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"77.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"97.99\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"51.30\" width=\"58.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"130.67\" y=\"19.87\" width=\"92.53\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"30.35\" width=\"108.72\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"40.83\" width=\"69.40\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"51.30\" width=\"83.28\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"126.00\" y=\"15.00\" width=\"1.00\" height=\"42.08\" style=\"fill:var(--line)\"/><rect x=\"124.50\" y=\"28.59\" width=\"4\" height=\"18\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>en dos columnas</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"30.35\" width=\"174.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"40.83\" width=\"203.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>solo traducción</span></div></div>" +
			"<div class=\"hcap\">la ventana de subtítulos con traducción: en dos filas, en dos columnas y solo traducción</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Iniciar subtítulos</td><td>Los inicia y los detiene. La línea de al lado dice qué pasa: apagados, cargando el modelo, escuchando o reiniciando el reconocimiento. El menú de la bandeja, un atajo propio y la cruz de la ventana hacen lo mismo.</td></tr>" +
			"<tr><td>Atajo de teclado</td><td>Inicia y detiene los subtítulos desde cualquier ventana. Nunca empieza un dictado y no puede repetir otro atajo.</td></tr>" +
			"<tr><td>Qué escuchar</td><td>«Todo el sonido del ordenador»: los subtítulos oyen todo lo que reproduce el ordenador, como antes. «Programas elegidos»: solo los programas que actives en la lista «Programas con sonido», por ejemplo una llamada sin música ni notificaciones. La lista muestra los programas que tienen sonido ahora y los elegidos antes, aunque no estén abiertos; cada uno con su icono, su estado —«reproduce sonido», «en silencio» o «no está abierto»— y una barra de nivel: viva en los activados, apagada en los que suenan pero los subtítulos no oyen. Se pueden activar varios programas a la vez, y «Actualizar» vuelve a leer la lista. Se elige el programa entero, con todos sus procesos, así que una pestaña del navegador no se puede separar. Un programa abierto desde uno de los elegidos puede oírse junto con él: Windows entrega el sonido de un programa junto con el de los programas que este ha abierto. Si ninguno de los programas activados reproduce sonido y el micrófono está apagado, los subtítulos esperan y lo dicen, en lugar de pasar por su cuenta a todo el sonido; los programas que empiezan o dejan de sonar se recogen sin reiniciar. Si Windows no sabe entregar el sonido de un solo programa, esta tarjeta no está disponible y los subtítulos escuchan todo el sonido.</td></tr>" +
			"<tr><td>Oír también mi micrófono</td><td>Añade al sonido elegido el micrófono elegido para el dictado; el dictado sigue funcionando como siempre. Tu voz va adonde va el resto de los subtítulos: a la ventana de subtítulos, a la traducción —también a un servidor de traducción externo, si es el elegido— y a la transcripción, si se guarda. Usa auriculares, o el micrófono oirá a los demás por segunda vez. Si el micrófono no se abre, los subtítulos siguen sin él y el registro dice por qué. Mientras el micrófono se oye, los subtítulos no esperan a los programas en silencio: la línea bajo su título dice que escuchan el micrófono y que los programas elegidos aún callan.</td></tr>" +
			"<tr><td>Idioma del habla</td><td>El idioma de lo que escuchas, aparte del idioma de dictado. El modelo es el que la pestaña «Idiomas» da a ese idioma. Un modelo de streaming escribe las palabras a medida que se dicen; los demás, cada frase cuando termina. Un modelo Whisper necesita muchos segundos por frase en un procesador, así que su texto va muy por detrás del habla; las frases acumuladas le llegan juntas y salen como una sola línea. Si el modelo de este idioma no está instalado o se quedaría muy atrás, al lado aparece el botón «Abrir «Idiomas»».</td></tr>" +
			"<tr><td>Traducción</td><td>El interruptor del encabezado activa la traducción e «Idioma de traducción» elige el idioma. Con traducción la ventana tiene dos partes: arriba, en un color más tenue, lo que se dijo, y abajo la traducción; el borde entre ellas se puede arrastrar con el ratón, y «Filas de texto» cuenta entonces para cada parte. El título de la ventana dice «Traducción» y los idiomas, por ejemplo EN → RU. El habla se corta en frases sobre la marcha y cada frase pasa enseguida a traducirse; el traductor recibe con ella las frases anteriores, así que una oración partida en trozos se traduce de corrido. Una frase que no se pudo traducir se muestra tal como se oyó. Si la traducción está activada pero nada puede traducir, una línea bajo el encabezado «Traducción» dice por qué; es el único lugar de la pestaña que avisa de que la ventana muestra el texto sin traducir. La traducción se guarda en un archivo aparte junto a la transcripción. El traductor se elige en el bloque «Traductor» de abajo, con una de sus tres tarjetas; el programa nunca lo cambia por su cuenta.</td></tr>" +
			"<tr><td>Traducir frases enteras</td><td>Corta el habla para la traducción no en las pausas, sino al final de las frases: un pequeño modelo de puntuación en el procesador detecta por el sentido dónde termina la frase, y el traductor la recibe entera, por eso la traducción llega un poco más tarde. Si una frase dura más de ocho segundos, el traductor «Alta calidad» y el servidor externo muestran primero un borrador de la traducción de lo dicho, y cuando la frase termina lo sustituye la traducción de la frase entera; solo esta va a la transcripción. Para ello hace falta el modelo Horizon Punctuation Small, 289 MB. Mientras no está, la fila dice «Todavía no hay ningún modelo para esto.» y tiene un botón que descarga el modelo y después activa el ajuste por sí solo; durante la descarga se ven el porcentaje y una cruz que la cancela. El modelo se borra en la pestaña «Modelos». Sin el modelo, o si deja de responder, el habla se corta en las pausas como antes.</td></tr>" +
			"<tr><td>Alta calidad</td><td>Un modelo de traducción en la tarjeta gráfica: traduce mejor que nadie, frase a frase, un momento después del habla. El traductor deduce por sí mismo el tema de la conversación y sus términos, a partir de lo que ya se ha dicho, y mantiene los mismos términos durante toda la conversación. Debajo, la tarjeta muestra los modelos de traducción descargados con las mismas tarjetas que los modelos de la pestaña «Idiomas»: el nombre, las barras de precisión y velocidad, cuánta memoria de la tarjeta gráfica necesita y cuánto ocupa en disco. Traduce el que tiene el interruptor activado; para cambiar de modelo, activa otro. Recomendamos Gemma 4 E4B: es más precisa con los términos. Un modelo que no cabe en la tarjeta gráfica o que aún se descarga no se puede elegir: su tarjeta explica por qué o muestra el porcentaje y una cruz que cancela la descarga. Tu propio archivo .gguf de la carpeta models también aparece en la lista, pero no está comprobado y puede que la traducción no funcione. Los demás modelos se descargan y se borran en la pestaña «Modelos»; la placa debajo de la lista lleva allí. Si todavía no hay ningún modelo, la tarjeta ofrece descargar el recomendado; si no cabe en tu tarjeta gráfica, en lugar de ofrecerlo explica por qué. El modelo se carga en la tarjeta gráfica cuando empiezan los subtítulos y sale de ella cuando terminan; si cambias de modelo durante los subtítulos, se carga el nuevo y las frases lo esperan.</td></tr>" +
			"<tr><td>Rápido</td><td>Un motor de traducción ligero en el procesador: una frase tarda unas centésimas de segundo y la traducción es más literal que la del modelo. Necesita paquetes de idioma de unos 35 MB cada uno. La fila «paquetes de idioma» muestra los pares que has añadido, por ejemplo English → Русский; «Añadir paquete» abre la lista de pares hacia el idioma de traducción actual con el tamaño que falta por descargar, y un clic en un par empieza la descarga. Solo hay paquetes desde y hacia el inglés, así que los demás pares se traducen en dos pasos, a través del inglés, y necesitan los dos paquetes; un paquete compartido se descarga una vez. La cruz junto a un par cancela la descarga o, con un segundo clic, quita el par junto con los paquetes que ningún otro par necesita. Cuando el idioma del habla se detecta automáticamente, se reconoce por las primeras palabras y se traduce el habla que tiene paquete.</td></tr>" +
			"<tr><td>Servidor externo</td><td>El mismo servidor que en la pestaña «Posprocesado»: OpenAI, Groq, tu propio vLLM — cualquiera con API compatible. Se configura y se prueba en esta tarjeta igual que allí, y un cambio en un sitio se ve en el otro; configurarlo aquí no lo activa para el posprocesado. Cada frase terminada de los subtítulos se envía a este servidor; el audio nunca sale. Los botones «Probar la conexión», «Borrar» y «Configurar» funcionan igual que en la pestaña «Posprocesado».</td></tr>" +
			"<tr><td>Ventana de subtítulos</td><td>Dónde está, qué tamaño tiene y qué tamaño tienen las letras. «Disposición» coloca las dos partes de la ventana con traducción una sobre otra —«en dos filas»— o una al lado de otra, «en dos columnas»: a la izquierda lo que se oye, a la derecha la traducción; el límite entre las columnas también se arrastra con el ratón, y cada columna ocupa toda la altura de la ventana, así que tiene el doble de líneas. Sin traducción, las tarjetas no cambian nada. La tercera tarjeta, «solo traducción», oculta lo que se oye: la ventana no se divide y muestra solo la traducción, y la transcripción se guarda como antes. «Tamaño del texto» se elige con una de tres fichas con letras; al lado se indica el tamaño elegido. El lugar se elige en el dibujo de una pantalla, igual que para la barra de dictado: un clic en uno de los nueve lugares pone la ventana ahí, y con «Sitio propio» puede ir a cualquier parte, arrastrando la marca del dibujo o la propia ventana; con varios monitores se puede elegir la pantalla. El tamaño se cambia con el ratón por los bordes y las esquinas; la altura se ajusta a filas enteras, y el ancho y las filas se recuerdan para cada resolución de pantalla. «Filas de texto» vale donde aún no hay tamaño, y «Restablecer el tamaño» olvida los que hay. La rueda del ratón sobre la ventana desplaza el texto hacia atrás tres filas por paso; mientras lees lo anterior, el texto nuevo no lo mueve, y la marca «a lo último ↓» del título vuelve al habla actual. En la pestaña son las filas: «Tamaño de la ventana» para el tamaño y su restablecimiento, «Sitio propio» para un lugar cualquiera, «Dónde mostrar la ventana» para el lugar en la imagen de la pantalla y «Pantalla» para el monitor.</td></tr>" +
			"<tr><td>Guardar la transcripción</td><td>Cada sesión escribe un archivo de texto en la carpeta transcripts junto al programa: una primera línea con la fecha, el idioma y el modelo, y luego cada línea terminada con la hora en que empezó. No se escribe nada hasta que la primera línea está terminada. Con la traducción activada, el nombre de la transcripción lleva original y el código del idioma hablado, y a su lado aparece un segundo archivo con translation y el código del idioma de destino, por ejemplo 2026-11-12_10-18-29_original_EN.txt y 2026-11-12_10-18-29_translation_RU.txt. La fila «Carpeta de transcripciones» muestra dónde están, y el botón «Abrir la carpeta» abre esa carpeta.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Las personas con las que hablas deben saber que se transcribe lo que dicen.</div>" +
			"<p class=\"wh\" id=\"s-meet\">La pestaña «Resúmenes»</p>" +
			"<p>Una reunión es una conversación que los subtítulos guardaron en un archivo: una llamada, una clase o un vídeo de más de un minuto. La pestaña las muestra todas, primero las más recientes, y la búsqueda sobre la lista busca no solo en los resúmenes, sino también en las propias conversaciones. Pulsa una tarjeta y la reunión se abre; la flecha a la izquierda del nombre, Esc o una pulsación en «Resúmenes» en el menú te devuelven a la lista.</p>" +
			"<p>Cualquier reunión puede tener un resumen: de qué se habló, qué se decidió y qué hay que hacer. Sus ajustes están debajo de la lista, en el bloque «Resumen».</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Escribir el resumen</td><td>El botón en la tarjeta de una reunión y dentro de ella. Si el modelo aún no está, la aplicación pregunta si descargarlo y escribe el resumen cuando el modelo está listo. Varias reuniones se ponen en cola, y la cruz junto al avance detiene el trabajo.</td></tr>" +
			"<tr><td>Escribir el resumen justo después de la reunión</td><td>Cuando detienes los subtítulos, el resumen se escribe solo si la conversación duró más de cinco minutos. Desactivado hasta que lo actives.</td></tr>" +
			"<tr><td>Idioma del resumen</td><td>En qué idioma escribir, sea cual sea el que se habló. Los resúmenes ya hechos no cambian.</td></tr>" +
			"<tr><td>En breve · Decidido · Por hacer · Preguntas abiertas · De qué se habló</td><td>Las partes del resumen; las vacías no aparecen. A la izquierda de un punto está la hora en que se habló de ello: pulsa el punto y la conversación se abre en ese momento.</td></tr>" +
			"<tr><td>Conversación</td><td>Todo el texto de la reunión con las horas. Si los subtítulos se tradujeron, un selector muestra la traducción o el original. La flecha de al lado es «Abrir el archivo de la transcripción».</td></tr>" +
			"<tr><td>Copiar</td><td>Pone el resumen como texto en el portapapeles, para pegarlo en un correo o un chat.</td></tr>" +
			"<tr><td>Escribir de nuevo</td><td>Escribe el resumen otra vez y sustituye al anterior.</td></tr>" +
			"<tr><td>Eliminar la reunión</td><td>Lleva la transcripción, la traducción y el resumen a la Papelera de reciclaje de Windows. Una memoria USB o una unidad de red no tiene Papelera: allí los archivos se eliminan para siempre, y la pregunta lo avisa.</td></tr>" +
			"</table>" +
			"<p>Un resumen puede equivocarse: el modelo confunde quién propuso qué y qué se decidió al final. Por eso los puntos llevan una hora: comprueba lo importante en la conversación. La aplicación no sabe quién habla: una tarea tiene responsable solo cuando el nombre se dijo en voz alta.</p>" +
			"<p>El resumen lo escribe el modelo Gemma 4 E4B en tu tarjeta gráfica y necesita 4 GB de su memoria. Sin una tarjeta así, las reuniones se abren, se buscan y se eliminan igual, solo que sin resúmenes. Si tu servidor traduce los subtítulos, el resumen también lo escribe él: no hace falta tarjeta gráfica, pero el texto de la conversación se le envía. Los subtítulos van primero: mientras necesitan la tarjeta gráfica, el resumen espera, y uno ya empezado cede el sitio y después se escribe desde el principio.</p>" +
			"<p>El resumen terminado es un archivo de texto en la carpeta transcripts junto a la transcripción, con la palabra summary en el nombre.</p>" +
			"<p class=\"wh\" id=\"s-stats\">La pestaña «Estadísticas»</p>" +
			"<p>Cuánto has dictado y cuánto tiempo te ha ahorrado. El programa guarda solo números por día: dictados, palabras, segundos de voz, idiomas, programas, modelos y tiempo de subtítulos; el texto de los dictados no está aquí. Las estadísticas se llevan siempre, aunque el historial esté apagado. Las palabras dictadas en programas de la lista «No registrar nunca desde estos programas» de la pestaña «Historial» se cuentan, pero van a «Otros» y no con el nombre del programa.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Totales</td><td>El periodo se elige con los botones «Semana», «Mes», «Trimestre», «Semestre» y «Año» —los últimos 7, 30, 90, 180 y 365 días hasta hoy—, «Todo el tiempo» y «Personalizado»; al lado se ven sus fechas. Un periodo personalizado añade los campos «desde» y «hasta»: un clic abre un calendario, se puede elegir cualquier día desde el primero de las estadísticas hasta hoy y, si el inicio queda después del final, el programa los intercambia. La elección se comparte con la tarjeta de «Estado» y se recuerda. Tres números: cuántos dictados, cuántas palabras tenían y cuántos minutos hablaste. «Ahorrado» es lo que tardarías en escribir esas palabras menos lo que hablaste, en minutos enteros; la línea de al lado muestra las dos partes.</td></tr>" +
			"<tr><td>Si escribes</td><td>Tu velocidad de escritura, de 10 a 150 palabras por minuto, 40 por defecto. Solo cambia «Ahorrado» en esta pestaña y en «Estado». Si escribir no lleva más que hablar, el ahorro es 0 y la línea lo dice.</td></tr>" +
			"<tr><td>Por días</td><td>Barras de palabras del periodo: hasta 31 días, por días; hasta medio año, por semanas de lunes a domingo; más tiempo y para todo el tiempo, por meses; el título del bloque dice qué muestran. El día, la semana o el mes actual está resaltado. Señala una barra para ver sus fechas y su número.</td></tr>" +
			"<tr><td>Idiomas</td><td>En qué idiomas dictaste: la proporción de palabras y cuántas. Cuando el idioma se detecta solo, el programa lo reconoce por las palabras del propio dictado y, si no lo consigue, escribe «Auto».</td></tr>" +
			"<tr><td>Programas</td><td>Adónde fue el texto: los cinco programas con más proporción de palabras, con el nombre que da el propio programa, por ejemplo Google Chrome, y el resto en una línea «Otros».</td></tr>" +
			"<tr><td>Velocidad</td><td>Cuánto pasa de media desde que sueltas las teclas hasta que se inserta el texto, para cada modelo de reconocimiento por separado, y cuántos dictados reconoció.</td></tr>" +
			"<tr><td>Subtítulos</td><td>Cuánto tiempo escucharon el sonido los subtítulos y cuánto de él se tradujo, y debajo la traducción por par de idiomas. El bloque aparece si hubo subtítulos en el periodo.</td></tr>" +
			"<tr><td>Restablecer estadísticas</td><td>Borra todos los números de todos los días. Antes, el programa pide confirmación.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\">Antes del primer dictado la pestaña muestra qué aparecerá aquí y el atajo con el que dictar.</p>" +
			"<p class=\"wh\" id=\"s-about\">«Acerca de» y «Contactos»</p>" +
			"<p>La pestaña «Acerca de» tiene un breve texto sobre qué es la aplicación y cómo está hecha, y la lista de todas las bibliotecas de terceros con las que está construida, con sus licencias. Los nombres son enlaces y llevan a las páginas de esos proyectos. También hay un enlace al repositorio, donde están el código fuente y todas las versiones.</p>" +
			"<p>«Contactos» tiene tres tarjetas: el correo, el repositorio y una página para fallos e ideas. Cada una dice para qué sirve y muestra la dirección, que puedes seleccionar y copiar. Abajo hay un solo botón: «Escribir» abre tu programa de correo con el destinatario ya puesto, «Abrir» abre el repositorio en el navegador e «Informar», la página de fallos e ideas. El icono junto a la dirección de correo la copia.</p>" +
			"<p class=\"wh\" id=\"s-files\">Qué hay en la carpeta de la aplicación</p>" +
			"<p>La aplicación es portátil: todo lo suyo está en una sola carpeta y no se esparce por ningún otro sitio.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>config.json</td><td>Todos tus ajustes en un solo archivo de texto. Puedes copiarlo a otro ordenador para no tener que configurarlo todo de nuevo.</td></tr>" +
			"<tr><td>holdtotype.log</td><td>El registro. Lo primero que conviene mirar si la aplicación se comporta de forma rara.</td></tr>" +
			"<tr><td>holdtotype-history.json</td><td>El historial de dictados, si lo activaste. Texto normal: si quieres, puedes simplemente borrar el archivo.</td></tr>" +
			"<tr><td>holdtotype-stats.json</td><td>Estadísticas: números por día, sin texto; borra el archivo para empezar de nuevo.</td></tr>" +
			"<tr><td>models</td><td>La carpeta con los modelos descargados, la parte más pesada con varios gigabytes: modelos de reconocimiento, modelos editores, el modelo de traducción de subtítulos y, en models/fast, los paquetes de idioma del traductor «Rápido». También se puede llevar a otro ordenador para no descargar nada de nuevo.</td></tr>" +
			"<tr><td>transcripts</td><td>Las transcripciones de los subtítulos, un archivo de texto por sesión, sus traducciones cuando la traducción está activada, y los resúmenes de las reuniones, con la palabra summary en el nombre. Son tus documentos: el desinstalador solo los borra si también le pides borrar los ajustes y los datos.</td></tr>" +
			"<tr><td>whisper-server, sherpa-server, llama-server, fast-translator</td><td>Los pequeños programas que ejecutan los modelos: whisper-server y sherpa-server con sherpa-online-server para el reconocimiento, llama-server para el modelo editor, llama-server-gpu para el modelo de traducción en la tarjeta gráfica y fast-translator para el traductor «Rápido». Sin ellos, un modelo es solo un archivo que nadie sabe leer.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-privacy\">Qué sale a internet y qué no</p>" +
			"<ul>" +
			"<li><b>La voz</b> no se guarda ni se envía, salvo que tú mismo hayas activado el reconocimiento en otro ordenador.</li>" +
			"<li><b>Los subtítulos</b> se reconocen aquí, igual que el dictado, y la transcripción se queda en la carpeta transcripts; con el reconocimiento en otro ordenador, las frases van a ese servidor; con la traducción por el servidor externo, cada frase terminada va a él.</li>" +
			"<li><b>El texto</b> no sale del equipo, salvo que tú mismo hayas activado un servidor externo de posprocesado.</li>" +
			"<li><b>El historial</b> es un archivo junto a la aplicación y se limpia según el plazo que tú fijes.</li>" +
			"<li><b>La red</b> hace falta para descargar un modelo, el modelo de traducción o un paquete de idioma, para buscar modelos en Hugging Face y para buscar actualizaciones. Esa comprobación se puede desactivar.</li>" +
			"<li><b>La clave</b> de un servicio externo se guarda cifrada por Windows y nunca llega al registro.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-trouble\">Si algo sale mal</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>El texto no aparece en el campo</td><td>El programa no acepta pegar desde el portapapeles. Activa «Escritura carácter a carácter» en la pestaña «Control y comportamiento» o añade un pequeño retraso antes de insertar.</td></tr>" +
			"<tr><td>El dictado no empieza</td><td>El atajo de teclado lo usa otro programa. Elige otro, mejor con la tecla Windows: esas combinaciones se ocupan menos.</td></tr>" +
			"<tr><td>Solo se grabó silencio</td><td>El micrófono no es el correcto o está silenciado. Abre la pestaña «Micrófono», mira el medidor de nivel y pulsa «Comprobar el micrófono».</td></tr>" +
			"<tr><td>El primer dictado llegó más tarde de lo normal</td><td>El modelo se carga en memoria la primera vez que se usa tras arrancar, y de nuevo después de quitarlo de la memoria: con el botón «Liberar», con el icono de la fila del modelo o con el ajuste «Descargar los modelos en reposo». Aun así la grabación empieza al momento, y el texto aparece en cuanto el modelo se carga. Si la espera te molesta, pon «Descargar los modelos en reposo» en la pestaña «Modelos» en «no descargar».</td></tr>" +
			"<tr><td>El modelo no está instalado</td><td>«Estado» y la línea de abajo de la ventana dicen para qué idioma falta el modelo. Descárgalo en la pestaña «Modelos» o elige otro modelo instalado para ese idioma en la pestaña «Idiomas».</td></tr>" +
			"<tr><td>Los subtítulos no se traducen</td><td>Bajo el título «Traducción» de la pestaña «Subtítulos y traducción», una línea dice por qué: el modelo de traducción o un paquete de idioma no está descargado o aún se descarga, el servidor externo no está configurado o el idioma de traducción es el mismo que el del habla. Descarga lo que falta, configura el servidor o elige otro traductor; el programa nunca cambia de traductor por su cuenta. Recuerda que «Servidor externo» envía cada frase reconocida a su dirección.</td></tr>" +
			"<tr><td>Pone «Reconocimiento no disponible»</td><td>Está elegido el reconocimiento en otro ordenador, pero no hay dirección. Escribe la dirección o vuelve a «En este ordenador».</td></tr>" +
			"<tr><td>El posprocesado no cambia nada</td><td>No hay ningún prompt marcado, no hay modelo elegido o el servidor externo no responde. El motivo está escrito en la propia pestaña, junto al interruptor.</td></tr>" +
			"<tr><td>El texto sale raro, con palabras cambiadas</td><td>Mira en «Reglas»: lo más probable es que haya actuado un reemplazo o un comando de voz.</td></tr>" +
			"<tr><td>Nada de lo anterior</td><td>«Sistema» → «Abrir el registro». La aplicación anota ahí todo lo que hace, y el motivo suele estar explicado con palabras.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\" style=\"margin-top:16px\">¿No encontraste la respuesta? Escribe un correo desde la pestaña «Contactos» o abre una incidencia en el repositorio. El autor lee las dos cosas.</p>",
		"S_WIZ_HELLO":      "Dos minutos de configuración",
		"S_WIZ_HELLO_TEXT": "{app} convierte tu voz en texto justo donde está el cursor: mantén la combinación, di una frase, suelta y el texto aparece. Todo se procesa en tu equipo; el audio nunca sale de él.",
		"S_WIZ_LATER":      "Todo lo que elijamos ahora se puede cambiar después en los ajustes.",
		"S_WIZ_MODEL_TEXT": "El modelo para tu idioma se elige por ti y se descarga en segundo plano.",
		"S_WIZ_PICKED":     "Elegido para: %s",
		"S_WIZ_DL_BG":      "Se descarga en segundo plano, puedes seguir",
		"S_WIZ_DL_FAIL":    "La descarga se detuvo: %s",
		"S_WIZ_RETRY":      "Volver a intentar",
		"S_WIZ_TRY_DL":     "El modelo aún se está descargando (%d%%). El campo funcionará en cuanto esté listo.",
		"S_WIZ_TRY_LOAD":   "Cargando el modelo…",
		"S_WIZ_TRY_LIVE":   "Con %s las palabras aparecen en la barra mientras todavía hablas.",
		"S_WIZ_DONE_DL":    "El modelo aún se está descargando. El dictado empezará a funcionar solo en cuanto esté listo.",
		"S_WIZ_INPUT_TEXT": "Esta es la combinación que mantendrás pulsada al hablar. Di algo y comprueba que la barra de nivel se mueve.",
		"S_WIZ_T_TRY":      "Prueba",
		"S_WIZ_TRY_PH":     "el texto aparecerá aquí",
		"S_WIZ_T_DONE":     "Listo",
		"S_WIZ_DONE_TEXT":  "{app} vive en la bandeja: clic izquierdo en el icono para los ajustes, clic derecho para el menú. Puedes dictar en cualquier ventana que tenga cursor de texto.",
		"S_AUTORUN":        "Iniciar con Windows",
		"S_AUTORUN_SUB":    "Una entrada en el inicio del usuario actual",
		"S_WIZ_SKIP":       "Omitir",
		"S_WIZ_BACK":       "Atrás",
		"S_WIZ_NEXT":       "Siguiente",
		"S_WIZ_FINISH":     "Finalizar",
		"S_WIZ_WAIT":       "Esperando la primera frase…",
		"S_WIZ_HEARD":      "Escuché:",
		"S_WIZ_HAVE":       "Todo lo necesario ya está descargado",
		"S_WIZ_TRY_TEXT":   "Coloca el cursor en el campo de abajo, mantén %s, di una frase y suelta.",
	}
	settingsStrings["it"] = map[string]string{
		"S_SUBS_ON": "I sottotitoli sono attivi",
		"S_SUBS_HERO_HINT": "avviali — una chiamata o un video diventano testo sullo schermo",
		"S_SUBS_HERO_START": "Avvia manualmente",
		"S_SUBS_HERO_STOP": "Ferma",
		"S_UPDATED_TO": "Aggiornato alla versione %s",
		"S_SUBS_HERO_LIVE": "%s · parole mentre vengono dette",
		"S_SUBS_HERO_PHRASES": "%s · testo dopo ogni frase",
		"S_NAV_SUBS": "Sottotitoli e traduzione",
		"S_SUBS_HINT": "L'app trascrive ciò che il computer riproduce — una chiamata, un video — e mostra le parole in una finestra sopra le altre.",
		"S_SUBS_NOTICE": "Le persone con cui parli devono sapere che le loro parole vengono trascritte.",
		"S_SUBS_START": "Avvia i sottotitoli",
		"S_SUBS_STOP": "Ferma i sottotitoli",
		"S_SUBS_OFF": "I sottotitoli sono spenti",
		"S_SUBS_LOADING": "Caricamento di %s…",
		"S_SUBS_LISTEN_LIVE": "In ascolto del suono del computer · %s, parole mentre vengono dette",
		"S_SUBS_LISTEN_PHRASES": "In ascolto del suono del computer · %s, testo dopo ogni frase",
		"S_SUBS_RESTARTING": "Il riconoscimento si sta riavviando…",
		"S_SUBS_LANG": "Lingua del parlato",
		"S_SUBS_LANG_SUB": "La lingua di ciò che ascolti, distinta dalla lingua di dettatura",
		"S_SUBS_M_LIVE": "Scriverà %s: le parole appaiono mentre vengono dette.",
		"S_SUBS_M_PHRASES": "Scriverà %s: il testo appare dopo la fine di ogni frase.",
		"S_SUBS_M_ABSENT": "Per questa lingua è scelto %s, ma non è installato.",
		"S_SUBS_M_WHISPER": "%s è un modello Whisper: sul processore gli servono molti secondi per frase, quindi il testo resterà molto indietro rispetto al parlato. Per i sottotitoli va meglio un modello in streaming o uno veloce.",
		"S_SUBS_GO_MODELS": "Apri «Lingue»",
		"S_SUBS_REMOTE": "Il riconoscimento avviene su un altro computer: ogni frase viene inviata a quel server.",
		"S_SUBS_TR": "Traduzione",
		"S_SUBS_TR_ONLY_SUB": "ciò che si sente è nascosto, la finestra non si divide",
		"S_SUBS_FPK_ABSENT": "Non scaricato",
		"S_SUBS_TR_LANG": "Lingua di traduzione",
		"S_SUBS_SENT": "Tradurre frasi intere",
		"S_SUBS_SENT_SUB": "un modello capisce dal senso dove finisce la frase, che viene tradotta per intero; la traduzione arriva un po' più tardi",
		"S_SUBS_SENT_NONE": "Ancora nessun modello per questo.",
		"S_PUNCT_FOR": "per i sottotitoli: trova la fine della frase",
		"S_PUNCT_USED": "usato per i sottotitoli: trova la fine della frase",
		"S_PUNCT_TIP": "un modello di punteggiatura sul processore: capisce dal senso dove finisce la frase, in 89 lingue",
		"S_PUNCT_DEL_USED": "Il modello «%s» è %s. Eliminarlo? I sottotitoli verranno di nuovo tradotti secondo le pause del parlato.",
		"S_SUBS_TR_MISS_MODEL_GET": "È scelta l'opzione «Alta qualità», ma il modello di traduzione si sta ancora scaricando, quindi per ora il testo è mostrato come è stato sentito.",
		"S_SUBS_TR_MISS_PACK_GET": "È scelta l'opzione «Veloce», ma il pacchetto di lingua %s si sta ancora scaricando, quindi per ora il testo è mostrato come è stato sentito.",
		"S_SUBS_TR_MISS_PACKS": "È scelta l'opzione «Veloce», ma per questa lingua di traduzione non c'è nessun pacchetto di lingua, quindi il testo è mostrato come è stato sentito.",
		"S_SUBS_TR_MISS_PACKS_GET": "È scelta l'opzione «Veloce», ma il pacchetto di lingua si sta ancora scaricando, quindi per ora il testo è mostrato come è stato sentito.",
		"S_SUBS_Q_HINT": "un modello sulla scheda grafica: la traduzione arriva frase per frase, un attimo dopo il parlato",
		"S_SUBS_F_HINT": "un motore leggero che funziona senza scheda grafica: traduce una frase in pochi centesimi di secondo, in modo più letterale del modello",
		"S_SUBS_F_USED": "occupato",
		"S_SUBS_F_NONE": "nessuno",
		"S_SUBS_F_GETTING": "scaricamento… %s%",
		"S_SUBS_F_AUTO": "La lingua parlata si riconosce dalle prime parole; si traduce il parlato per cui c'è un pacchetto.",
		"S_SUBS_F_TWO": "%s si traduce in due passaggi: prima in inglese, poi in %s.",
		"S_SUBS_F_TO_DE": "tedesco",
		"S_SUBS_F_TO_ES": "spagnolo",
		"S_SUBS_F_TO_FR": "francese",
		"S_SUBS_F_TO_IT": "italiano",
		"S_SUBS_F_TO_PL": "polacco",
		"S_SUBS_F_TO_UK": "ucraino",
		"S_SUBS_F_TO_RU": "russo",
		"S_SUBS_F_ADD": "Aggiungi pacchetto",
		"S_SUBS_ADD_TITLE": "Aggiungi un pacchetto di lingua",
		"S_SUBS_ADD_HAVE": "già scaricato",
		"S_SUBS_ADD_HINT": "Il motore leggero ha pacchetti solo da e verso l'inglese. Le altre coppie si traducono in due passaggi — prima in inglese, poi dall'inglese — e servono entrambi i pacchetti.",
		"S_SUBS_PACK_DLG": "Download del pacchetto di lingua",
		"S_SUBS_PACK_ASK": "Il pacchetto di lingua «%s» non è scaricato (%s). Iniziare lo scaricamento?",
		"S_SUBS_API_HINT": "Un server esterno traduce i sottotitoli: OpenAI, Groq, il vostro vLLM — qualsiasi cosa con API compatibile. È lo stesso server della post-elaborazione: se lo cambiate qui, cambia anche lì.",
		"S_SUBS_API_NONE": "non configurato",
		"S_SUBS_API_WARN": "⚠ Il testo riconosciuto dei sottotitoli andrà a questo indirizzo. L’audio non esce mai. La chiave è salvata cifrata.",
		"S_SUBS_API_CLEAR_MORE": "I sottotitoli restano senza traduzione finché non scegliete un altro traduttore.",
		"S_SUBS_ROWS_SUB": "con la traduzione attiva — in ogni parte della finestra",
		"S_SUBS_ROWS_SUB_COLS": "con la traduzione su due colonne — il doppio: lì le righe sono lunghe la metà",
		"S_SUBS_LAYOUT": "Disposizione",
		"S_SUBS_LAYOUT_ROWS": "su due righe",
		"S_SUBS_LAYOUT_COLS": "su due colonne",
		"S_SUBS_LAYOUT_ONLY": "solo traduzione",
		"S_SUBS_ROWS_SUB_ONLY": "la finestra non si divide: tante righe in tutta la finestra",
		"S_SUBS_LAYOUT_TIP": "il confine tra le parti si trascina con il mouse",
		"S_SUBS_TR_SAME": "La lingua della traduzione è la stessa del parlato: non c'è nulla da tradurre.",
		"S_SUBS_WHO_QUALITY": "Alta qualità",
		"S_SUBS_WHO_TITLE": "Traduttore",
		"S_LISTEN_TITLE": "Cosa ascoltare",
		"S_LISTEN_LEAD": "I sottotitoli ascoltano tutto l'audio del computer o solo i programmi scelti, per esempio solo la chiamata, senza musica né notifiche.",
		"S_LISTEN_ALL": "Tutto l'audio del computer",
		"S_LISTEN_ALL_HINT": "tutto ciò che riproduce il computer: chiamate, video, musica, notifiche",
		"S_LISTEN_APPS": "Programmi scelti",
		"S_LISTEN_APPS_HINT": "solo ciò che riproducono i programmi che attivi qui sotto",
		"S_LISTEN_HEAD": "Programmi con audio",
		"S_LISTEN_REFRESH": "Aggiorna",
		"S_LISTEN_PLAY": "riproduce audio",
		"S_LISTEN_QUIET": "in silenzio",
		"S_LISTEN_GONE": "non avviato",
		"S_LISTEN_WHOLE": "Si sceglie il programma intero: le schede del browser non si possono separare.",
		"S_LISTEN_EMPTY": "Al momento nessun programma riproduce audio. Avvia l'audio nel programma che ti serve e premi «Aggiorna».",
		"S_LISTEN_WAIT": "I sottotitoli inizieranno ad ascoltare appena uno dei programmi scelti riprodurrà audio.",
		"S_LISTEN_NONE": "Attiva almeno un programma, altrimenti i sottotitoli non hanno niente da ascoltare.",
		"S_LISTEN_CANT": "Su questo computer Windows non fornisce l'audio di un singolo programma. I sottotitoli ascoltano tutto l'audio.",
		"S_LISTEN_MIC": "Sentire anche il mio microfono",
		"S_LISTEN_MIC_SUB": "anche la tua voce finirà nei sottotitoli e nella traduzione; usa le cuffie, altrimenti il microfono sentirà gli altri una seconda volta",
		"S_LISTEN_ON": "ascoltano %s",
		"S_LISTEN_ON_ALL": "ascoltano tutto l'audio del computer e il microfono",
		"S_LISTEN_OFF": "avviali — il parlato di %s diventa testo sullo schermo",
		"S_LISTEN_OFF_ALL": "avviali — l'audio del computer e il microfono diventano testo sullo schermo",
		"S_LISTEN_OFF_NONE": "attiva i programmi nella scheda «%s»: i sottotitoli ascolteranno solo quelli",
		"S_LISTEN_WAIT1": "aspettano %s: il programma non riproduce ancora audio",
		"S_LISTEN_WAITN": "aspettano %s: nessuno riproduce ancora audio",
		"S_LISTEN_WAIT0": "aspettano: attiva almeno un programma nella scheda «%s»",
		"S_LISTEN_STATE1": "I sottotitoli aspettano %s: il programma non riproduce ancora audio",
		"S_LISTEN_STATEN": "I sottotitoli aspettano %s: nessuno riproduce ancora audio",
		"S_LISTEN_STATE0": "I sottotitoli aspettano: attiva almeno un programma qui sotto",
		"S_LISTEN_AND": " e ",
		"S_LISTEN_SEP": ", ",
		"S_LISTEN_MORE_ON": "one:%d altro programma|other:altri %d programmi",
		"S_LISTEN_MORE_OFF": "one:%d altro programma|other:altri %d programmi",
		"S_LISTEN_MORE_WAIT": "one:%d altro programma|other:altri %d programmi",
		"S_LISTEN_MIC_ON": "il microfono",
		"S_LISTEN_MIC_OFF": "del microfono",
		"S_LISTEN_MICQ1": "ascoltano il microfono; %s non riproduce ancora audio",
		"S_LISTEN_MICQN": "ascoltano il microfono; i programmi scelti non riproducono ancora audio",
		"S_LISTEN_MICQ0": "ascoltano il microfono; nessun programma scelto",
		"S_SUBS_WHO_SERVER": "Server esterno",
		"S_SUBS_TRM_CHECKING": "Controllo del file…",
		"S_SUBS_TRM_READY": "Pronto",
		"S_SUBS_TRM_RUNNING": "Pronto, caricato sulla scheda grafica",
		"S_SUBS_TRM_BAD": "Il file nella cartella models è danneggiato o incompleto",
		"S_SUBS_TRM_ERR": "Non scaricato: %s",
		"S_SUBS_TRM_SMALL": "Questo computer non può usarlo: serve una scheda grafica con almeno %s GB di memoria propria, la tua ha %s GB.",
		"S_SUBS_TRM_INTEGRATED": "Questo computer non può usarlo: ha solo la grafica integrata, che condivide la memoria del computer.",
		"S_SUBS_TRM_NOCARD": "Questo computer non può usarlo: Windows non segnala alcuna scheda grafica.",
		"S_SUBS_TRM_UNKNOWN": "Questo computer non può usarlo: questa versione di Windows non descrive la sua scheda grafica.",
		"S_SUBS_TRM_DOWN": "Non è partito: %s",
		"S_SUBS_TRM_DEL_SURE": "Eliminare?",
		"S_SUBS_TRM_W_VULKAN": "il driver grafico non offre Vulkan",
		"S_SUBS_TRM_W_DEVICE": "il motore non vede questa scheda grafica",
		"S_SUBS_TRM_W_MEMORY": "non c'è abbastanza memoria libera sulla scheda grafica",
		"S_SUBS_TRM_W_CRASH": "il motore si è fermato durante il caricamento",
		"S_SUBS_TRM_W_TIMEOUT": "il motore non ha risposto in tempo",
		"S_SUBS_TRM_W_PORT": "la sua porta è occupata da un altro programma",
		"S_SUBS_TRM_W_EXE": "manca llama-server-gpu.exe accanto al programma",
		"S_NAV_MEET": "Riassunti",
		"S_MEET_HINT": "delle conversazioni di più di un minuto che i sottotitoli hanno salvato in un file",
		"S_MEET_FIND": "Cerca nei riassunti…",
		"S_MEET_EMPTY": "Qui compariranno le conversazioni che i sottotitoli salvano in un file.",
		"S_MEET_SUM": "Riassunto",
		"S_MEET_AUTO": "Scrivere il riassunto subito dopo la riunione",
		"S_MEET_AUTO_SUB": "quando fermi i sottotitoli, se la conversazione è durata più di cinque minuti",
		"S_MEET_LANG": "Lingua del riassunto",
		"S_MEET_WHO": "Il riassunto lo scrive %s, lo stesso modello che traduce i sottotitoli. La conversazione resta su questo computer.",
		"S_MEET_WHO_ONLY": "Il riassunto lo scrive %s. La conversazione resta su questo computer.",
		"S_MEET_WHO_SERVER": "Il riassunto lo scrive il tuo server, lo stesso che traduce i sottotitoli. Il testo della conversazione gli viene inviato.",
		"S_MEET_NEED": "Per il riassunto serve il modello %s, %s.",
		"S_MEET_GETTING": "Scaricamento di %s · %s",
		"S_MEET_NOCARD": "Per il riassunto serve una scheda grafica con 4 GB di memoria, e questo computer non ce l'ha.",
		"S_MEET_NOSAVE": "La trascrizione non viene salvata, qui non compariranno nuove riunioni.",
		"S_MEET_SAVE_ON": "Attiva il salvataggio",
		"S_MEET_MAKE": "Scrivi il riassunto",
		"S_MEET_RETRY": "Riprova",
		"S_MEET_REDO": "Riscrivi",
		"S_MEET_DEL": "Elimina la riunione",
		"S_MEET_BACK": "Tutti i riassunti",
		"S_MEET_STOP": "Ferma",
		"S_MEET_FILE": "Apri il file della trascrizione",
		"S_MEET_PLACE": "Mostra questo punto della conversazione",
		"S_MEET_ST_QUEUE": "attende il suo turno…",
		"S_MEET_ST_SUBS": "attende la fine dei sottotitoli…",
		"S_MEET_ST_MODEL": "attende il modello…",
		"S_MEET_ST_LOAD": "carica il modello…",
		"S_MEET_ST_READ": "legge la conversazione…",
		"S_MEET_ST_WRITE": "scrive il riassunto…",
		"S_MEET_ST_READ_N": "legge la conversazione, parte %s di %s…",
		"S_MEET_ST_WRITE_N": "scrive il riassunto, parte %s di %s…",
		"S_MEET_BRIEF": "In breve",
		"S_MEET_DECIDED": "Deciso",
		"S_MEET_TODO": "Da fare",
		"S_MEET_OPEN": "Domande aperte",
		"S_MEET_TOPICS": "Di cosa si è parlato",
		"S_MEET_N_DECIDED": "deciso %s",
		"S_MEET_N_TODO": "da fare %s",
		"S_MEET_N_OPEN": "domande %s",
		"S_MEET_TALK": "Conversazione",
		"S_MEET_TR": "traduzione",
		"S_MEET_ORIG": "originale",
		"S_MEET_NONE": "Ancora nessun riassunto",
		"S_MEET_DEL_ASK": "Eliminare la riunione «%s»? La trascrizione e tutto ciò che la riguarda finiranno nel Cestino di Windows.",
		"S_MEET_DEL_GONE": "Eliminare la riunione «%s»? La trascrizione e tutto ciò che la riguarda verranno eliminati per sempre: questa unità non ha il Cestino.",
		"S_MEET_DEL_TITLE": "Eliminazione di una riunione",
		"S_MEET_BUSY": "Questa riunione non si può eliminare adesso: il suo riassunto è ancora in fase di scrittura.",
		"S_MEET_ERR": "Il riassunto non è riuscito: %s.",
		"S_MEET_W_EMPTY": "il modello ha restituito una risposta vuota",
		"S_MEET_W_FILE": "il file non è stato scritto",
		"S_MEET_W_WINDOW": "il contesto del modello sul tuo server è troppo piccolo per questa conversazione",
		"S_MEET_W_NOSERVER": "il server non ha risposto",
		"S_MEET_W_SERVER": "il server ha risposto con un errore (%s)",
		"S_SUBS_TRM_DL": "Scarica",
		"S_SUBS_TRM_CANCEL": "Annulla",
		"S_SUBS_TRM_DEL": "Elimina",
		"S_SUBS_TRM_TERMS": "Condizioni d'uso del modello",
		"S_SUBS_Q_AUTO": "L'argomento della conversazione e i suoi termini il traduttore li ricava da solo, da ciò che è già stato detto.",
		"S_TRM_F_G4": "più precisa con i termini",
		"S_TRM_F_G3": "il modello precedente",
		"S_TRM_F_TG": "il testo più scorrevole; non tiene conto dell'argomento della conversazione",
		"S_TRM_F_EU": "lingue europee; serve una scheda grafica da 8 GB in su",
		"S_TRM_OWN_TIP": "il file %s dalla cartella models",
		"S_TRM_OWN_WARN": "non verificato: la traduzione potrebbe non riuscire",
		"S_TRM_NOFIT": "non entra: serve una scheda grafica da %s GB in su, la tua ha %s GB",
		"S_TRM_VRAM": "memoria della scheda grafica: %s GB",
		"S_TRM_NOTOPIC": "non tiene conto dell'argomento della conversazione",
		"S_TRM_DISK": "%s su disco",
		"S_TRM_NONE": "Ancora nessun modello di traduzione.",
		"S_TRM_GET": "Scarica %s · %s",
		"S_TRM_LIB_TIP": "un modello di traduzione sulla scheda grafica: %s",
		"S_TRM_LIB_FOR": "per tradurre i sottotitoli: %s",
		"S_TRM_REC": "consigliato",
		"S_TRM_FITS": "entra nella scheda grafica",
		"S_SUBS_TR_MISS_CARD": "È scelta l'opzione «Alta qualità», ma la scheda grafica di questo computer non va bene, quindi il testo è mostrato come è stato sentito.",
		"S_SUBS_TR_MISS_MODEL": "È scelta l'opzione «Alta qualità», ma il modello di traduzione non è scaricato, quindi il testo è mostrato come è stato sentito.",
		"S_SUBS_TR_MISS_START": "È scelta l'opzione «Alta qualità», ma il modello di traduzione non è partito sulla scheda grafica, quindi fino al prossimo avvio dei sottotitoli il testo è mostrato come è stato sentito.",
		"S_SUBS_TR_MISS_SERVER": "È scelta l'opzione «Server esterno», ma non è configurato, quindi il testo è mostrato come è stato sentito.",
		"S_SUBS_WHO_FAST": "Veloce",
		"S_SUBS_FPK": "pacchetti di lingua",
		"S_SUBS_FPK_CHECKING": "Controllo dei file…",
		"S_SUBS_FPK_BAD": "Un file del pacchetto è danneggiato o incompleto",
		"S_SUBS_FPK_ERR": "Non scaricato: %s",
		"S_SUBS_FPK_EXE": "manca fast-translator.exe accanto al programma",
		"S_SUBS_TR_MISS_PACK": "È scelta l'opzione «Veloce», ma il pacchetto di lingua %s non è scaricato, quindi il testo è mostrato come è stato sentito.",
		"S_SUBS_TR_MISS_LANG": "È scelta l'opzione «Veloce», ma la lingua del parlato non è stata riconosciuta dalle parole, quindi fino al prossimo avvio dei sottotitoli il testo è mostrato come è stato sentito.",
		"S_SUBS_TR_MISS_FAST": "È scelta l'opzione «Veloce», ma il motore di traduzione leggero non è partito, quindi fino al prossimo avvio dei sottotitoli il testo è mostrato come è stato sentito.",
		"S_SUBS_KEY": "Scorciatoia da tastiera",
		"S_SUBS_KEY_SUB": "Avvia e ferma i sottotitoli da qualsiasi finestra",
		"S_SUBS_SAVE": "Salva la trascrizione",
		"S_SUBS_SAVE_SUB": "Un file di testo per sessione nella cartella transcripts accanto al programma, e un secondo con la traduzione quando la traduzione è attiva",
		"S_SUBS_FOLDER": "Cartella delle trascrizioni",
		"S_SUBS_WINDOW": "Finestra dei sottotitoli",
		"S_SUBS_ROWS": "Righe di testo",
		"S_SUBS_SIZE": "Dimensione del testo",
		"S_SUBS_SIZE_S": "Piccolo",
		"S_SUBS_SIZE_M": "Medio",
		"S_SUBS_SIZE_L": "Grande",
		"S_SUBS_BOX": "Dimensione della finestra",
		"S_SUBS_BOX_SUB": "trascina i bordi e gli angoli della finestra con il mouse; la dimensione viene ricordata per ogni risoluzione dello schermo, e «Righe di testo» vale finché non c'è",
		"S_SUBS_BOX_BTN": "Ripristina la dimensione",
		"S_SUBS_BOX_DONE": "La finestra torna alla dimensione predefinita",
		"S_SUBS_FREE": "Posto tuo",
		"S_SUBS_FREE_SUB": "la finestra si può trascinare ovunque, la posizione viene ricordata per ogni risoluzione dello schermo",
		"S_SUBS_POS": "Dove mostrare la finestra",
		"S_SUBS_POS_SCHEME_SUB": "fai clic sullo schermo: la finestra va lì",
		"S_SUBS_POS_DRAG_SUB": "trascina il segno o la finestra stessa: va dove vuoi",
		"S_SUBS_MON": "Schermo",
		"S_SUBS_MON_SUB": "su quale monitor mostrare la finestra dei sottotitoli",
		"S_TITLE": "{app} — Impostazioni", "S_DICT_HINT": "Termini, nomi e abbreviazioni separati da virgole — un suggerimento per l'ascolto, non comandi. Vale per Whisper; il russo tramite GigaAM lo ignora. Il set predefinito segue la lingua di riconoscimento finché non scrivi il tuo.",
		"S_TR_DEFAULT": "Cambiare la lingua di uscita del testo", "S_TR_TARGET": "Lingua di uscita del testo predefinita", "S_TR_ASK": "Chiedere la lingua di uscita del testo", "S_TR_ASK_NEVER": "Non chiedere — tradurre subito",
		"S_SRCLANG_SUB": "la parlate voi; determina il modello di riconoscimento",
		"S_TR_LANGS_SUB": "queste lingue diventano pulsanti sulla barra all’inserimento",
		"S_TR_UNAVAIL": "%s non sa tradurre — il testo resterà nella lingua di partenza",
		"S_TR_GET_WHISPER": "Scarica %s per la traduzione (%d MB)",
		"S_TR_STANDIN": "%s non sa tradurre — la barra proporrà %s",
		"S_TR_LOCK": "%s non può essere tolta dall’elenco — è la lingua di uscita del testo predefinita. Scegliete un’altra lingua predefinita e allora %s potrà essere esclusa.",
		"S_TR_LOCK_OK": "Capito",
		"S_TR_ONE": "Sono spuntate più lingue, ma senza domanda la traduzione andrà sempre in una sola — %s (lingua di uscita predefinita). Le altre restano spuntate ma disabilitate.",
		"S_TR_NOMODEL": "%s non sa tradurre. Se continuate, la traduzione sarà spenta e non disponibile finché lavora questo modello.",
		"S_TR_CONFIRM": "Confermare",
		"S_TR_ASK_ALWAYS": "Chiedere ogni volta", "S_TR_ASK_TIMEOUT": "Chiedere, con timeout", "S_TR_SECONDS": "Timeout, s",
		"S_TR_LANGS": "Lingue nel dialogo",
		"S_LLM_HINT": "I profili spuntati si applicano uno dopo l'altro, dall'alto in basso, nella dettatura normale. Niente spuntato: il testo viene inserito così com'è.",
		"S_PROF_ADD": "Aggiungi", "S_PROF_NAME": "Nome", "S_PROF_PROMPT": "Prompt", "S_PROF_TEST": "Prova",
		"S_HOTKEY": "Scorciatoia da tastiera", "S_CHANGE": "Cambia…", "S_UILANG": "Lingua dell'interfaccia", "S_AUTO": "Come il sistema",
		"S_SEC_SOUND": "Suono", "S_BEEP": "Segnali acustici", "S_SOUND": "Suono del segnale",
		"S_SND_SPEECH": "Voce di Windows", "S_SND_CHIME": "Campanello", "S_SND_SOFT": "Morbido", "S_SND_MARIMBA": "Marimba",
		"S_SND_BLIP": "Blip", "S_SND_POP": "Pop",
		"S_AUTOENTER": "Premi Invio dopo l'inserimento (invio auto)", "S_RESTORE": "Ripristina appunti dopo l'inserimento",
		"S_NAV_HISTORY": "Cronologia", "S_HIST_ON": "Conservare la cronologia delle dettature", "S_HIST_ON_SUB": "solo testo, su questo computer; l'audio non viene mai salvato",
		"S_HIST_DAYS": "Quanti giorni conservare", "S_HIST_MAX": "Quante voci conservare",
		"S_HIST_SKIP": "Non registrare mai da questi programmi", "S_HIST_SKIP_SUB": "separati da virgole: keepass.exe, 1password.exe", "S_SKIP_ADD_DLG": "Aggiunta di un programma", "S_SKIP_EDIT_DLG": "Modifica del programma", "S_SKIP_NAME": "Nome del programma", "S_SKIP_NAME_SUB": "Il nome del file senza percorso: keepass.exe. Un asterisco finale prende tutte le versioni: 1password*", "S_SKIP_OPEN": "Programmi aperti adesso", "S_SKIP_REFRESH": "Aggiorna l'elenco", "S_SKIP_PICKED": "%d di %d scelti", "S_SKIP_NONE": "Niente scelto", "S_SKIP_EMPTY": "L'elenco è vuoto — la cronologia si tiene da tutti i programmi", "S_SKIP_ADD_BTN": "Aggiungi un programma", "S_SKIP_HINT": "Quello che detti in questi programmi non finisce nella cronologia. L'incollaggio funziona come sempre.",
		"S_HIST_LIST": "Voci", "S_HIST_CLEAR": "Svuota", "S_HIST_TILL": "fino al %s", "S_HIST_TILL1": "fino a domani", "S_HIST_TILL_FULL": "Sarà eliminato il %s — conservazione %s", "S_HIST_LIST_HINT": "Quello che è stato dettato: copiare, incollare in qualsiasi finestra o cancellare.", "S_HIST_COPY": "Copia",
		"S_HIST_KEEP": "Per quanto conservare",
		"S_UNIT_MIN": "minuti",
		"S_UNIT_HOUR": "ore",
		"S_UNIT_DAY": "giorni",
		"S_HIST_FIND": "Cerca nella cronologia…", "S_HIST_EMPTY": "Ancora nessuna cronologia", "S_HIST_ASK": "Eliminare tutta la cronologia delle dettature?",
		"S_SEC_CMD": "Comandi vocali", "S_CMD_HINT": "Ciò che dici diventa un a capo, un segno, un annullamento, la cancellazione dell'ultimo inserimento o una forma per la frase invece di finire nel testo. Riconosciuti come parole intere, applicati dall'alto in basso, dopo le sostituzioni; i comandi di forma agiscono alla fine della dettatura.",
		"S_CMD_ADD": "Aggiungi un comando", "S_CMD_PRESET": "Aggiungi quelli soliti", "S_CMD_PH": "la frase che dirai",
		"S_CMD_NEWLINE": "a capo", "S_CMD_PARAGRAPH": "nuovo paragrafo", "S_CMD_TEXT": "inserire testo", "S_CMD_CANCEL": "annullare la dettatura",
		"S_CMD_TEXT_PH": "cosa inserire", "S_CMD_EMPTY": "Ancora nessun comando", "S_CMD_DEL": "Elimina il comando",
		"S_CMD_P_NEWLINE": "nuova riga", "S_CMD_P_PARAGRAPH": "nuovo paragrafo", "S_CMD_P_CANCEL": "annulla",
		"S_CMD_UNDO": "cancellare l'ultimo inserimento", "S_CMD_HEADING": "trasformare in titolo", "S_CMD_LIST": "trasformare in elenco",
		"S_CMD_CAPITAL": "iniziale maiuscola", "S_CMD_QUOTES": "mettere tra virgolette", "S_CMD_NOSTOP": "togliere il punto finale",
		"S_CMD_HEADING_PH": "segno prima del titolo, ad es. #", "S_CMD_LIST_PH": "parole che uniscono l'ultima voce, ad es. e", "S_CMD_QUOTES_PH": "segni di apertura e chiusura, ad es. «»",
		"S_CMD_END_NOTE": "Dillo alla fine della dettatura; detto da solo, dà forma alla successiva.",
		"S_CMD_UNDO_NOTE": "Dillo da solo. Cancella l'ultimo inserimento se da allora non hai scritto né cliccato e la finestra è la stessa; il testo che c'era già non viene mai toccato.",
		"S_CMD_P_UNDO": "cancella questo", "S_CMD_P_HEADING": "come titolo", "S_CMD_P_LIST": "come elenco", "S_CMD_P_CAPITAL": "con maiuscola",
		"S_CMD_P_QUOTES": "tra virgolette", "S_CMD_P_NOSTOP": "senza punto", "S_CMD_P_AND": "e, ed", "S_CMD_P_MARKS": "«»",
		"S_SEC_REPLACE": "Sostituzioni dopo il riconoscimento", "S_REPLACE_HINT": "Ciò che è stato sentito male diventa ciò che intendevi — subito dopo il riconoscimento, prima dei prompt. Applicate dall'alto in basso.",
		"S_REPL_WHOLE_FULL": "Solo parole intere", "S_REPL_CASE_FULL": "Distingui le maiuscole", "S_CMD_ACTION": "Azione",
		"S_FM_ADD": "Aggiungi",
		"S_TIP_REPL_LANG": "La regola agisce solo quando detti nella lingua scelta. «tutte le lingue» — agisce sempre.",
		"S_TIP_REPL_CASE": "Maiuscole e minuscole contano: «git» e «Git» sono parole diverse. Disattivato — il caso è ignorato.",
		"S_TIP_REPL_WHOLE": "La sostituzione agisce solo se il testo è una parola a sé. Disattivato — anche dentro altre parole.",
		"S_TIP_CMD_ACTION": "Cosa succede quando pronunci la frase: a capo, nuovo paragrafo, un tuo testo, annullamento della dettatura, cancellazione dell'ultimo inserimento o una forma per la frase — titolo, elenco, iniziale maiuscola, virgolette o senza punto finale.",
		"S_LIST_FILTER_PH": "cerca…",
		"S_REPL_DEL": "Elimina la sostituzione",
		"S_LIST_NOTHING": "Nessun risultato: «%s»",
		"S_FM_T_REPL_ADD": "Aggiunta di una sostituzione", "S_FM_T_REPL_EDIT": "Modifica della sostituzione",
		"S_FM_T_CMD_ADD": "Aggiunta di un comando", "S_FM_T_CMD_EDIT": "Modifica del comando",
		"S_MT_DEL": "Eliminazione del modello", "S_MT_DEL_PROMPT": "Eliminazione del prompt", "S_MT_DL": "Download del modello",
		"S_MT_TR_OFF": "Disattivazione della traduzione", "S_MT_TR_ONE": "Traduzione senza chiedere", "S_MT_TR_LOCK": "Lingua di uscita predefinita",
		"S_MT_REMOTE": "Server remoto", "S_MT_POST": "Server esterno", "S_MT_HIST": "Svuotamento della cronologia",
		"S_MT_RESET": "Ripristino delle impostazioni", "S_MT_EXE": "Percorso del server",
		"S_DICT_ADD": "Aggiungi una parola", "S_FM_T_DICT_ADD": "Aggiunta di una parola", "S_DICT_EMPTY": "Ancora nessuna parola",
		"S_DICT_ADD_PH": "una parola o più separate da virgole",
		"S_DICT_NOMODEL": "Il modello attuale %s non supporta il dizionario: solo i modelli Whisper lo leggono.",
		"S_OV_FREE": "Posto tuo", "S_OV_FREE_SUB": "la barra si può trascinare ovunque",
		"S_OVPOS_DRAG_SUB": "trascina la barra con il mouse: va dove vuoi",
		"S_OVMON_N": "Schermo %d",
		"S_POST_ENABLE": "Attiva la post-elaborazione",
		"S_API_SUM_URL": "indirizzo", "S_API_SUM_MODEL": "modello", "S_API_SUM_KEY": "chiave", "S_API_SUM_TIMEOUT": "attesa",
		"S_API_SUM_STATE": "stato", "S_API_NO_MODEL": "non indicato",
		"S_API_NONE": "non configurato: la post-elaborazione resta locale",
		"S_POSTAPI_SETUP": "Configura", "S_API_EDIT": "Modifica", "S_API_KEY_DEL": "Elimina la chiave", "S_API_DLG": "Server esterno",
		"S_LLM_BLOCK": "Modelli installati", "S_LLM_IN_MEM": "in memoria", "S_LLM_EJECT": "Scarica dalla memoria", "S_LLM_FOUND": "trovati %d", "S_LLM_NOSEARCH": "nessuna ricerca", "S_LLM_SEARCH_HINT": "Digita il nome del modello e premi «Cerca»", "S_LLM_INSTALLED": "installati",
		"S_LLM_SUM_MODEL": "modello", "S_LLM_SUM_SIZE": "dimensione", "S_LLM_SUM_COUNT": "installati", "S_LLM_SUM_RAM": "memoria",
		"S_LLM_NOPICK": "non scelto", "S_NO_PROMPTS": "Ancora nessun prompt", "S_PROF_DRAG": "trascina per riordinare",
		"S_PROF_NAME_PH": "come chiamare il prompt", "S_PROF_TEST_PH": "scrivi una frase per provare",
		"S_PF_NEW": "Nuovo prompt", "S_PF_EDIT": "Modifica del prompt",
		"S_POST_NO_MODEL": "attiva, ma nessun modello scelto", "S_POST_NO_API": "attiva, ma il server non è configurato", "S_POST_BAD": "il server non ha risposto: %s", "S_POST_NO_PROMPT": "attiva, ma nessun prompt selezionato", "S_API_TEST": "Prova connessione", "S_API_TEST_RUN": "Controllo…", "S_API_TEST_OK": "Il server ha risposto", "S_API_CLEAR": "Cancella", "S_API_CLEAR_ASK": "Cancellare indirizzo, modello e chiave del server esterno? La post-elaborazione torna al modello locale.", "S_RAM_AVAIL": "Memoria disponibile: %s GB di %s GB", "S_RAM_OF": "%s GB di %s GB",
		"S_REPL_ADD": "Aggiungi una sostituzione", "S_REPL_FROM_PH": "git hub", "S_REPL_TO_PH": "GitHub",
		"S_REPL_WHOLE": "parole intere", "S_REPL_CASE": "maiuscole", "S_REPL_EMPTY": "Ancora nessuna sostituzione",
		"S_PASTE_DELAY": "Ritardo prima di inserire", "S_PASTE_DELAY_SUB": "quando il programma non è ancora pronto",
		"S_OVPOS": "Dove mostrare la barra", "S_OVPOS_SUB": "al cursore — accanto al punto in cui scrivi; se l'app non lo espone, accanto al puntatore",
		"S_OVPOS_CARET": "Al cursore",
		"S_OVTEXT": "Mostrare il testo riconosciuto", "S_OVTEXT_SUB": "sulla barra dopo l'inserimento, invece del numero di caratteri",
		"S_OVERLAY": "Mostra la barra", "S_OVERLAY_SUB": "durante la dettatura lo schermo mostra che è in corso la registrazione", "S_TYPEMODE": "Digitazione carattere per carattere",
		"S_RECLANG": "Lingua del parlato", "S_RECAUTO": "Auto",
		"S_LANG_KEY": "Scorciatoia propria", "S_LANG_KEY_SET": "Assegna…", "S_LANG_KEY_CLEAR": "Rimuovi la scorciatoia", "S_LANG_KEY_HINT": "Tienila premuta per dettare in questa lingua con il suo modello. La scorciatoia principale continua a usare la lingua del parlato scelta sopra.",
		"S_DL": "Scarica", "S_DEL": "Elimina",
		"S_M_BASE": "veloce, PC modesti", "S_M_SMALL": "bilanciato", "S_M_MED": "Whisper per qualsiasi lingua; quello che traduce", "S_M_TURBO": "massima precisione su CPU", "S_M_GIGAAM": "più preciso in russo, punteggia da sé", "S_M_PARAKEET": "25 lingue europee, punteggia da sé",
		"S_THREADS":  "Thread CPU", "S_MINMS": "Registrazione min, ms", "S_MAXSEC": "Registrazione max, s",
		"S_AUTOSTART": "Avvia whisper-server automaticamente", "S_PORT": "Porta", "S_SERVEREXE": "Percorso whisper-server", "S_SERVEREXE_SUB": "si compila da sé; cambialo solo se il server sta altrove", "S_EXE_RESET": "Ripristina", "S_EXE_WARN": "L'app trova whisper-server accanto a sé. Con un percorso scritto a mano, spostando la cartella il riconoscimento non parte più. Cambiarlo?", "S_RESET_ALL": "Ripristina le impostazioni", "S_RESET_ALL_SUB": "tutto torna di fabbrica, tranne modelli e cronologia", "S_RESET_ALL_BTN": "Ripristina", "S_RESET_ALL_ASK": "Riportare tutte le impostazioni di fabbrica? Modelli, cronologia e prompt restano.", "S_RELOAD_CFG": "Rileggi config.json", "S_RELOAD_CFG_SUB": "se hai modificato il file a mano", "S_RELOAD_CFG_BTN": "Rileggi", "S_UPD_FOUND": "È uscita la versione %s", "S_THEME": "Colore", "S_THEME_SUB": "il colore della finestra, della barra e dell'icona", "S_THEME_GREEN": "Verde", "S_THEME_AMBER": "Ambra", "S_THEME_BLUE": "Blu", "S_THEME_PINK": "Rosa", "S_THEME_EDITOR": "Editor", "S_THEME_NEON": "Neon", "S_WND_MAX": "Riempi lo schermo", "S_WND_RESTORE": "Torna alla dimensione precedente", "S_WND_MIN": "Riduci nell'area di notifica", "S_WND_CLOSE": "Chiudi la finestra", "S_SKIN": "Design", "S_SKIN_SUB": "carattere, forme, effetti e movimento", "S_SKIN_TERMINAL": "Terminale", "S_SKIN_SOFT": "Morbido", "S_SKIN_PAPER": "Documento", "S_SKIN_FLUENT": "Fluent", "S_SKIN_STUDIO": "Studio",
		"S_SERVERURL": "Server esterno (URL)", "S_URLHINT": "Se impostato, il server locale non parte",
		"S_STT_SRV": "Server di riconoscimento",
		"S_STT_SRV_HINT": "I modelli Whisper girano in un programma separato. Può funzionare su questo computer o su un altro — scegli quale usare.",
		"S_SRV_LOCAL": "Su questo computer",
		"S_SRV_REMOTE": "Su un altro computer",
		"S_SRV_REMOTE_HINT": "Lo stesso whisper-server, avviato altrove: un server di casa, una macchina con scheda grafica, il computer accanto.",
		"S_SRV_K_AUTO": "avvio automatico",
		"S_SRV_K_FILE": "file",
		"S_SRV_K_ADDR": "indirizzo",
		"S_SRV_K_CHECK": "ultimo controllo",
		"S_SRV_NEAR": "whisper-server.exe accanto all’app",
		"S_SRV_NOADDR": "non impostato",
		"S_SRV_NOCHECK": "mai controllato",
		"S_SRV_LOCAL_DLG": "Server di riconoscimento locale",
		"S_SRV_ADDR": "Indirizzo del server",
		"S_SRV_ADDR_SUB": "indirizzo di whisper-server sull’altra macchina, porta inclusa",
		"S_SRV_ON": "attivo",
		"S_SRV_OFF": "disattivato",
		"S_SRV_K_THREADS": "thread CPU",
		"S_SRV_K_PORT": "porta",
		"S_SRV_DOWN": "Riconoscimento non disponibile",
		"S_SRV_DOWN_WHY": "il server di riconoscimento remoto non è configurato — imposta il suo indirizzo nelle impostazioni",
		"S_SRV_DOWN_GO": "Apri le impostazioni del server",
		"S_SRV_WARN_NOW": "La dettatura non funziona adesso: è scelto il server remoto, ma manca il suo indirizzo.",
		"S_SRV_WARN_LATER": "Appena verrà scelto un modello Whisper, il riconoscimento non funzionerà: manca l’indirizzo del server remoto.",
		"S_SAVED":      "Salvato",
		"S_ABOUT_HTML": "<p><b>Voce → testo alla posizione del cursore.</b></p><p>Posiziona il cursore, tieni la scorciatoia, parla, rilascia — il testo viene inserito.</p><p>Completamente locale e offline. Tecnologie: <b>Go + WinAPI</b>, <b>WebView2</b>, <b>whisper.cpp</b>, <b>llama.cpp</b>, <b>miniaudio</b>; modelli da Hugging Face.</p><p>I log non superano mai ~2 MB.</p>",
		  "S_SEARCH": "Trova un'impostazione…",
		"S_GRP_GENERAL": "Generale", "S_GRP_SPEECH": "Elaborazione vocale", "S_GRP_INFO": "Info", "S_NAV_POST": "Post-elaborazione", "S_NAV_HELP": "Guida", "S_NAV_CONTACTS": "Contatti", "S_HIST_ADD": "Aggiungi", "S_CONTACT_MAIL": "E-mail", "S_DICT_MODEL": "Modello di riconoscimento", "S_LIB_ACC": "precisione", "S_LIB_SPD": "velocità",
		"S_HELP_TOC": "In questa pagina",
		"S_HELP_TOC_SHOW": "Mostra l’indice — la finestra si allarga",
		"S_HELP_TOC_HIDE": "Nascondi l’indice e ripristina la larghezza",
		"S_CONTACT_TITLE": "Contattare",
		"S_ABOUT_DEPS": "Moduli esterni",
		"S_ABOUT_DEPS_HINT": "Codice di terzi incluso nell’app e le sue licenze. Un clic sul nome apre la pagina del progetto.",
		"S_DEP_WHISPER": "esegue i modelli Whisper",
		"S_DEP_LLAMA": "post-elaborazione, modelli GGUF, traduzione dei sottotitoli sulla scheda grafica (llama-server-gpu.exe)",
		"S_DEP_VULKAN": "intestazioni e libreria di importazione del motore per la scheda grafica; il runtime di Vulkan arriva con il driver grafico",
		"S_DEP_BERGAMOT": "il motore di traduzione leggero sul processore (fast-translator.exe) e i suoi pacchetti di lingua",
		"S_DEP_SHERPA": "motore di GigaAM, Parakeet, Canary, Qwen, Moonshine",
		"S_DEP_GGML": "libreria di tensori dentro whisper.cpp e llama.cpp",
		"S_DEP_ONNX": "esegue i modelli dentro sherpa-onnx e, come onnxruntime.dll accanto al programma, il modello di fine frase in punct-engine.exe",
		"S_DEP_WEBVIEW": "finestra delle impostazioni su WebView2",
		"S_DEP_WV2RT": "componente di Windows che disegna quella finestra",
		"S_DEP_MALGO": "cattura dal microfono",
		"S_DEP_MINIAUDIO": "livello audio dentro malgo",
		"S_DEP_WS": "collegamento con sherpa-server",
		"S_DEP_XSYS": "chiamate WinAPI da Go",
		"S_DEP_WINLOADER": "caricamento delle DLL dentro go-webview2",
		"S_DEP_PLEX": "carattere dell’interfaccia",
		"S_DEP_HF": "catalogo da cui si scaricano i modelli",
		"S_CONTACT_HINT": "Una domanda personale va per e-mail. Un bug o un’idea è meglio annotarli nel repository: lì li vedono tutti e si vede che cosa ne è stato fatto.",
		"S_CONTACT_REPO": "Repository",
		"S_CONTACT_ISSUES": "Bug e idee",
		"S_CONTACT_WRITE": "Scrivi",
		"S_CONTACT_OPEN": "Apri",
		"S_CONTACT_REPORT": "Segnala",
		"S_CONTACT_COPY": "Copia",
		"S_CONTACT_MAIL_WHY": "Una domanda non per tutti: un’impostazione, il lavoro, qualcosa di personale.",
		"S_CONTACT_REPO_WHY": "Il codice del programma, tutte le versioni e come compilarlo da sé.",
		"S_CONTACT_ISSUES_WHY": "Un bug o un’idea sotto gli occhi di tutti, con la risposta e ciò che è stato fatto.",
		"S_STATE_ACTIVE": "Riconosce",
		"S_STATE_USED": "Modelli in uso",
		"S_STATE_INST": "Installati localmente",
		"S_STATE_INST_SUB": "modelli su disco, pronti da assegnare",
		"S_PRESETS": "Quale modello per quale lingua",
		"S_PRESETS_HINT": "Il modello della riga «Auto» serve tutte le lingue che non ne hanno uno proprio — nell’elenco sono in grigio. Fate clic su una lingua per assegnarle il suo. Lo stesso modello riconosce anche quale lingua si parla quando la lingua di partenza non è impostata.",
		"S_MFOLDER": "Modello proprio",
		"S_DICT_SAVE": "Salva",
		"S_OWNM_SUB": "Aggiungete un modello locale di riconoscimento vocale",
		"S_OWNM_ONEFILE": "Un file",
		"S_OWNM_FOLDERF": "Cartella con i file del modello",
		"S_OWNM_S1": "Aprite la cartella dei modelli",
		"S_OWNM_S1S": "Cartella di destinazione:",
		"S_OWNM_S2": "Copiate il modello",
		"S_OWNM_S2S": "Scegliete una delle strutture supportate",
		"S_OWNM_S3": "Riavviate l’applicazione",
		"S_OWNM_S3S": "Il modello apparirà per le lingue che supporta",
		"S_AS_AUTO": "come il rilevamento automatico",
		"S_REC_CHIP": "consigliato",
		"S_BACK_AUTO": "Tornare al rilevamento automatico",
		"S_LANGS_COUNT": "lingue: %d",
		"S_LANGS_UNKNOWN": "lingue: sconosciute",
		"S_TR_EN": "traduce in %d lingue",
		"S_TR_LIST": "traduce: %s",
		"S_DL_GOING": "scaricamento:",
		"S_OPEN_FOLDER": "Apri la cartella",
		"S_UNLOAD_GO": "Libera",
		"S_UNLOADED": "Liberato",
		"S_NOT_FOR_LANG": "%s non riconosce questa lingua",
		"S_MANUAL_NOTE": "Non scaricabile dall’app — la licenza vieta la ridistribuzione. Scaricate l’archivio da soli e scompattatelo in models/moonshine-uk.",
		"S_MANUAL_LINK": "Scarica tu stesso",
		"S_HF_FIT": "solo quelli adatti a questo computer",
		"S_HF_HIDDEN": "nascosti: %s",
		"S_WIZ_SKIP_DL": "Scarica più tardi",
		"S_WIZ_SKIP_NOTE": "Senza modello la dettatura non funzionerà. Potete scaricarlo nella scheda «Modelli».",
		"S_M_GIGAAM2": "la generazione precedente del modello russo: stessa velocità, ma senza punteggiatura",
		"S_M_MOONUK": "modello ucraino Moonshine: veloce e leggero, senza punteggiatura",
		"S_M_LOCAL": "trovato nella cartella models; proprietà sconosciute, perciò niente barre",
		"S_ALL_LANGS": "tutte le lingue",
		"S_NAV_LIBRARY": "Modelli",
		"S_LIB_COUNT": "one:%d modello|other:%d modelli",
		"S_LIB_NONE": "Non è ancora installato nulla.",
		"S_LIB_GET": "Modelli da scaricare",
		"S_LIB_GET_ASR": "Per la dettatura e i sottotitoli — modelli che trasformano la voce in testo.",
		"S_LIB_GET_TRM": "Per tradurre i sottotitoli — modelli di traduzione, consigliamo %s.",
		"S_LIB_GET_MOVE": "Un modello scaricato passa in «Modelli installati».",
		"S_LIB_GET_ALL": "Tutto ciò che il programma propone è già installato.",
		"S_LIB_HF": "Ricerca su Hugging Face",
		"S_LIB_HF_HINT": "Per la post-elaborazione — modelli che correggono il testo. Trovate un modello e scaricatelo: comparirà in «Modelli installati», e si attiva nella scheda «Post-elaborazione».",
		"S_LIB_USE_DICT": "usato per la dettatura: %s",
		"S_LIB_USE_DICT_SUBS": "usato per la dettatura: %s, e per i sottotitoli",
		"S_LIB_USE_SUBS": "usato per i sottotitoli",
		"S_LIB_USE_POST": "usato per la post-elaborazione",
		"S_LIB_USE_TR": "usato per tradurre i sottotitoli",
		"S_LIB_UNUSED": "non in uso",
		"S_LIB_TURN_ON": "attivare:",
		"S_LIB_DEL_USED": "Il modello «%s» è %s. Eliminarlo? Lì bisognerà scegliere un altro modello.",
		"S_LIB_DEL_LANGS": "Il modello «%s» è %s. Eliminarlo? Al suo posto lavorerà il modello di «Auto».",
		"S_LIB_DEL_NOAUTO": "Il modello «%s» è %s. Eliminarlo? Il modello di «Auto» non è installato — la dettatura in queste lingue non funzionerà finché non lo scarichi.",
		"S_LIB_DEL_AUTO": "Il modello «%s» è %s. Eliminarlo? «Auto» passerà a %s.",
		"S_LIB_DEL_LAST": "Il modello «%s» è %s. Eliminarlo? Su questo computer non c’è un altro modello di riconoscimento: la dettatura non funzionerà finché non ne scaricherete uno.",
		"S_JUMP_BLOCK": "Scheda «%s», blocco «%s»",
		"S_JUMP_CARD": "Scheda «%s», riquadro «%s»",
		"S_TERMS_PLATE": "Condizioni d’uso ↗",
		"S_HF_CLEAR": "Cancella",
		"S_HF_HAVE": "installato",
		"S_LANG_GET_OTHER": "Scaricare un altro modello:",
		"S_LANG_NONE": "Su questo computer non ci sono modelli adatti.",
		"S_NOT_INST_SIZE": "non installato · %s",
		"S_POST_FIND": "Trovare e scaricare un altro modello:",
		"S_POST_DROP": "Eliminare quello che non serve:",
		"S_POST_NONE": "Su questo computer non c’è un modello editor.",
		"S_POST_FIND_ONE": "Trovare e scaricare un modello:",
		"S_RAM_ABOUT": "≈%s di memoria",
		"S_OVPOS_SCHEME_SUB": "fai clic sullo schermo: la barra va lì",
		"S_OVDRAG": "Trascinala dove vuoi",
		"S_OVMON": "Schermo",
		"S_OVMON_SUB": "su quale monitor mostrare la barra",
		"S_OVMON_CURSOR": "Lo schermo con il cursore",
		"S_M_NEMOTRON": "scrive mentre parli: il testo appare sulla barra in diretta; 40 lingue, punteggia da sé",
		"S_M_TINY": "il più piccolo e veloce, per macchine molto modeste; sensibilmente meno preciso",
		"S_STATE_LOADED": "In memoria in questo momento",
		"S_STATE_WEEK": "Questa settimana",
		"S_ST_SUMMARY": "Riepilogo", "S_ST_OVERLAY": "Barra a schermo", "S_ST_BEEP": "Segnale acustico", "S_ST_AUTORUN": "Avvio con Windows", "S_ST_POST": "Post-elaborazione", "S_ST_LOCAL": "in locale", "S_ST_CHECKED": "verificato %s", "S_ST_GB": "%s GB", "S_ST_MB": "%s MB", "S_ST_ON_M": "attivo", "S_ST_OFF_M": "spento", "S_ST_MIC_OK": "il segnale è buono", "S_ST_MIC_BAD": "il microfono non risponde", "S_ST_CHECK": "Controlla", "S_ST_RECOG": "riconosciuto da %s", "S_ST_VER": "Versione %s", "S_ST_LATEST": "l'ultima", "S_ST_OUTDATED": "non aggiornata", "S_ST_UPD_OK": "hai l'ultima versione", "S_ST_UPD_DL": "Scarico l'aggiornamento…",
		"S_ST_QUICK": "Impostazioni rapide",
		"S_ST_MODELS": "Modelli",
		"S_ST_READY": "Pronto a dettare",
		"S_ST_OFF": "Spento nell'area di notifica",
		"S_ST_OFF_SUB": "la scorciatoia non fa nulla finché non la riattivi",
		"S_ST_ENABLE": "Accendi",
		"S_ST_GOTO": "Apri questa impostazione nella sua scheda",
		"S_NAV_STATS": "Statistiche",
		"S_STATS_TODAY": "Oggi",
		"S_STATS_CARD_EMPTY": "Ancora nessuna dettatura. Qui vedrai quanto hai dettato e quanto tempo hai risparmiato.",
		"S_STATS_AT_WPM": "one:a %d parola al minuto|other:a %d parole al minuto",
		"S_STATS_SUMMARY": "Totali",
		"S_STATS_PERIOD": "Periodo",
		"S_STATS_PALL": "Da sempre",
		"S_STATS_PW": "Settimana",
		"S_STATS_PM": "Mese",
		"S_STATS_PQ": "Trimestre",
		"S_STATS_PH": "Semestre",
		"S_STATS_PY": "Anno",
		"S_STATS_PCUSTOM": "Personalizzato",
		"S_STATS_IN_W": "Ultima settimana",
		"S_STATS_IN_M": "Ultimo mese",
		"S_STATS_IN_Q": "Ultimo trimestre",
		"S_STATS_IN_H": "Ultimo semestre",
		"S_STATS_IN_Y": "Ultimo anno",
		"S_STATS_IN_ALL": "Da sempre",
		"S_STATS_FROM": "dal",
		"S_STATS_TO": "al",
		"S_STATS_FROM_A": "Inizio del periodo",
		"S_STATS_TO_A": "Fine del periodo",
		"S_STATS_BYWEEK": "Per settimana",
		"S_STATS_BYMONTH": "Per mese",
		"S_STATS_BYWEEK_HINT": "Parole alla settimana; la settimana in corso è evidenziata",
		"S_STATS_CAL": "Scegli una data",
		"S_STATS_CAL_PREV": "Mese precedente",
		"S_STATS_CAL_NEXT": "Mese successivo",
		"S_STATS_CAL_TODAY": "Oggi",
		"S_STATS_WEEK_TIP": "Settimana %s: %s",
		"S_STATS_F_COUNT": "Dettature",
		"S_STATS_F_WORDS": "Parole",
		"S_STATS_F_SPEECH": "Minuti di parlato",
		"S_STATS_F_SAVED": "Risparmiato",
		"S_STATS_PER": "one:≈ %d parola ciascuna|other:≈ %d parole ciascuna",
		"S_STATS_TODAY_N": "oggi %s",
		"S_STATS_WPM": "one:%d parola al minuto|other:%d parole al minuto",
		"S_STATS_WPM_LBL": "Se digiti",
		"S_STATS_WPM_SUB": "tempo di digitazione meno tempo di parlato",
		"S_STATS_WHY": "digitazione %s − parlato %s",
		"S_STATS_WHY_NONE": "la digitazione %s non dura più del parlato %s",
		"S_STATS_BYDAY": "Per giorno",
		"S_STATS_BYDAY_HINT": "Parole al giorno; oggi è evidenziato",
		"S_STATS_BYMONTH_HINT": "Parole al mese; il mese in corso è evidenziato",
		"S_STATS_LANGS": "Lingue",
		"S_STATS_LANGS_HINT": "Quota di parole in ogni lingua",
		"S_STATS_APPS": "Programmi",
		"S_STATS_APPS_HINT": "Dove hai dettato: quota di parole",
		"S_STATS_OTHER": "Altri",
		"S_STATS_SPEED": "Velocità",
		"S_STATS_SPEED_HINT": "Quanto si aspetta in media il testo dopo aver rilasciato i tasti",
		"S_STATS_SUBS": "Sottotitoli",
		"S_STATS_LISTENED": "Ascoltato",
		"S_STATS_TRANSLATED": "Tradotto",
		"S_STATS_TR_SHARE": "%s del tempo",
		"S_STATS_PAIRS_HINT": "Traduzione per coppia di lingue",
		"S_STATS_PRIVACY": "Le statistiche restano solo su questo computer: numeri per giorno, senza il testo delle dettature.",
		"S_STATS_RESET": "Azzera le statistiche",
		"S_STATS_RESET_ASK": "Azzerare tutte le statistiche? I numeri di tutti i giorni verranno eliminati e non si potranno recuperare.",
		"S_MT_STATS": "Azzeramento delle statistiche",
		"S_STATS_EMPTY_TITLE": "Ancora nessuna dettatura",
		"S_STATS_EMPTY_SUB": "Tieni premuta la scorciatoia e parla. Dopo la prima dettatura qui compariranno le parole al giorno, le lingue, i programmi e la velocità di riconoscimento.",
		"S_STATS_WORDS": "one:%d parola|other:%d parole",
		"S_STATS_DICTS": "one:%d dettatura|other:%d dettature",
		"S_STATS_SEC": "%s s",
		"S_STATS_H": "%s h",
		"S_STATS_M": "%s min",
		"S_STATS_HM": "%s h %s min",
		"S_ST_HOTKEY_GO": "Cambia la scorciatoia",
		"S_ST_UPD_LAST": "Versione %s — l'ultima",
		"S_ST_UPD_HAVE": "Versione %s disponibile",
		"S_ST_MEM": "%s GB liberi su %s",
		"S_ST_MEM_SUB": "in memoria: %s · su disco: %s, %s GB",
		"S_ST_MEM_NONE": "niente",
		"S_ST_LANG": "Lingua parlata",
		"S_ST_ASR": "Riconoscimento",
		"S_ST_ON": "attivo",
		"S_ST_OFF_W": "spento",
		"S_ST_ON_F": "attiva",
		"S_ST_OFF_F": "spenta",
		"S_ST_ACTIVE": "attiva",
		"S_ST_IDLE": "non avviata",
		"S_ST_DISK": "su disco, %s",
		"S_ST_AUTORUN_SUB": "l'app non si avvia da sola",
		"S_ST_OVERLAY_SUB": "visibile durante la registrazione",
		"S_REPL_LANG": "Lingua della regola",
		"S_REPL_LANG_ALL": "tutte le lingue",
		"S_M_CANARY": "inglese, tedesco, spagnolo, francese — e traduce tra loro da sé",
		"S_M_QWEN3": "circa 30 lingue, punteggia da sé; il più pesante e preciso del catalogo",
		"S_POSTAPI": "Server esterno",
		"S_POST_HINT": "Corregge il testo riconosciuto secondo i vostri prompt: toglie gli intercalari, sistema la punteggiatura, cambia lo stile. Spento — il testo è inserito così com’è.",
		"S_POST_MODEL": "Modello",
		"S_SRC_LOCAL": "Locale",
		"S_SRC_USED": "in uso",
		"S_HF_GO": "Cerca",
		"S_POSTAPI_HINT": "Vuoto di default — tutta la post-elaborazione è locale. Inserite un indirizzo e i prompt girano su un server esterno: OpenAI, Groq, il vostro vLLM — qualsiasi cosa con API compatibile.",
		"S_POSTAPI_URL": "Indirizzo",
		"S_POSTAPI_URL_SUB": "vuoto = il modello locale; esempio: https://api.openai.com/v1",
		"S_POSTAPI_MODEL": "Modello",
		"S_POSTAPI_KEY": "Chiave API",
		"S_POSTAPI_KEY_SET": "chiave salvata (cifrata con Windows DPAPI)",
		"S_POSTAPI_KEY_NONE": "nessuna chiave",
		"S_POSTAPI_SAVE": "Salva chiave",
		"S_POSTAPI_TIMEOUT": "Attesa della risposta", "S_SEC_SHORT": "s",
		"S_POSTAPI_WARN": "⚠ Il testo riconosciuto delle dettature andrà a questo indirizzo. L’audio non esce mai. La chiave è salvata cifrata.",
		"S_POSTAPI_ASK": "Inviare il testo riconosciuto a %s? L’audio resta su questo computer, ma il testo lo lascerà.",
		"S_POSTAPI_BADGE": "server esterno",
		"S_NOT_INSTALLED": "non installato",
		"S_NAV_STATE": "Stato", "S_NAV_DICT": "Controlli e comportamento", "S_NAV_MIC": "Microfono", "S_NAV_MODELS": "Lingue",
		"S_NAV_TEXT": "Regole", "S_NAV_TR": "Traduzione", "S_NAV_SYSTEM": "Sistema", "S_NAV_ABOUT": "Informazioni",
		"S_STATE_HINT": "tieni premuto e parla — il testo arriva dov'è il cursore",
		"S_STATE_PROC": "Post-elaborazione",
		"S_CHANGE_MODEL": "Cambia", "S_PICK_MODEL": "Scegli", "S_STATE_GET": "Scarica",
		"S_RETRY": "Riprova", "S_BERR_OPEN": "Apri le impostazioni del server",
		"S_STATE_LAST": "Ultima dettatura", "S_STATE_COPY": "Copia", "S_STATE_MEM": "Memoria",
		"S_STATE_MEM_SUB": "i modelli restano caricati, la prima frase non aspetta",
		"S_HOTMODE":       "Modo", "S_HOTMODE_HOLD": "tenere premuto", "S_HOTMODE_TOGGLE": "interruttore",
		"S_SUB_HOTMODE": "tieni premuti i tasti, oppure premi una volta per iniziare e una per fermare",
		"S_SILENCE":     "Ferma al silenzio", "S_SILENCE_MS": "Pausa prima di fermare, ms",
		"S_SUB_SILENCE": "modo «interruttore»: quando hai già parlato, una pausa chiude la registrazione come se premessi di nuovo i tasti",
		"S_SUB_SILENCE_MS": "quanto puoi restare in silenzio; non si ferma mai prima delle tue prime parole",
		"S_SUB_MINMS":   "ignora le pressioni accidentali",
		"S_SUB_ENTER":   "invia subito il messaggio",
		"S_SUB_CLIP":    "immagini e file tornano come erano",
		"S_SUB_TYPE":    "serve dove un campo rifiuta di incollare",
		"S_SEC_OVERLAY": "Avviso a schermo",
		"S_MIC_CHECK":   "Controlla il microfono", "S_MIC_CHECK_SUB": "tre secondi di registrazione e un verdetto: livello, distorsione, se c'è voce", "S_MIC_CHECKING": "Controllo…",
		"S_MCHECK": "Controlla i modelli installati", "S_MCHECK_SUB": "confronta i file con le somme di riferimento; un modello danneggiato va eliminato e scaricato di nuovo", "S_MCHECK_GO": "Controlla", "S_MCHECK_RUN": "Controllo…",
		"S_IDLE_UNLOAD": "Scaricare i modelli quando inattivi",
		"S_IDLE_UNLOAD_SUB": "se per il tempo scelto non ci sono stati né dettatura né sottotitoli, i modelli liberano la memoria; la dettatura successiva ricarica il modello e il testo arriva qualche secondo dopo",
		"S_IDLE_NEVER": "non scaricare",
		"S_IDLE_5": "dopo 5 minuti",
		"S_IDLE_10": "dopo 10 minuti",
		"S_IDLE_30": "dopo 30 minuti",
		"S_IDLE_60": "dopo un'ora",
		"S_HIST_INSERT": "Incolla",
		"S_MIC": "Microfono", "S_MIC_DEFAULT": "Predefinito di sistema", "S_MIC_REFRESH": "Aggiorna l'elenco",
		"S_MIC_LEVEL": "Livello d'ingresso", "S_MIC_QUIET": "silenzio",
		"S_SUB_THREADS": "più thread non è sempre più veloce — misura sulla tua macchina",
		"S_SEC_LLM":     "Modello editor",
		"S_PUNCT":       "Punteggiatura e maiuscole", "S_SUB_PUNCT": "da dove arrivano punteggiatura e maiuscole",
		"S_PUNCT_MODEL": "dal modello", "S_PUNCT_LLM": "dal modello editor", "S_PUNCT_OFF": "togliere",
		"S_SUB_DICT": "Dizionario", "S_SUB_PROMPTS": "Prompt",
		"S_SUB_TRTARGET": "il testo viene tradotto in essa; il dialogo sulla barra la propone per prima",
		"S_REMOTE_ABOUT": "È impostato un server remoto: l'audio viene inviato lì e la promessa qui sopra non vale finché è attivo.",
		"S_UPD":          "Aggiornamenti", "S_UPD_CHECK": "Cerca aggiornamenti", "S_UPD_AUTO": "Controlla all'avvio",
		"S_SUB_UPD":  "l'unica richiesta di rete oltre allo scaricamento dei modelli",
		"S_UPD_NONE": "Hai l'ultima versione", "S_BADGE_MODELS": "Modelli installati", "S_BADGE_MISS": "Un modello non è scaricato", "S_BADGE_SYSTEM": "Avvisi da controllare", "S_BADGE_HIST": "Voci nella cronologia", "S_LOG_OPEN": "Apri il registro", "S_LOG": "Registro", "S_LOG_SUB": "tutto ciò che l'app scrive su di sé", "S_UPD_AVAIL": "È disponibile la versione %s.",
		"S_UPD_GO": "Aggiorna", "S_UPD_ERR": "Controllo non riuscito", "S_UPD_DL": "Scaricamento dell'aggiornamento…",
		"S_SEC_SERVICE": "Servizio", "S_SUB_AUTOSTART": "disattiva se avvii il server da solo",
		"S_SUB_PORT":    "il riconoscitore si riavvia da sé",
		"S_MODEL_READY": "Modello scaricato — scegli per passare a lui",
		"S_FIT_OK":      "ci sta", "S_FIT_WARN": "al limite", "S_FIT_BAD": "memoria insufficiente", "S_RAM": "Memoria del computer:",
		"S_HF_PH":       "Nome del modello — per es. qwen2.5 instruct",
		"S_NO_LLM":      "Ancora nessun modello installato — cercane uno nel campo di ricerca qui sotto.",
		"S_NO_LLM_PROF": "I prompt diventano disponibili appena è installato un modello — il blocco «Modello» in alto in questa scheda.",
		"S_UPDATED":     "Ultimo aggiornamento del modello", "S_PROF_EDIT": "Modifica", "S_PROF_CLOSE": "Riduci",
		"S_CONFIRM_DEL": "Eliminare il modello «%s»? Si potrà scaricare di nuovo.", "S_FREE": "liberi",
		"S_REMOTE_WARN":    "L'audio verrà inviato a questo server. La modalità locale è spenta.",
		"S_REMOTE_ASK":     "L'audio non sarà più elaborato su questo computer e verrà inviato a %s. Attivare la modalità remota?",
		"S_REMOTE_BADGE":   "REMOTO",
		"S_OK":             "Sì", "S_CANCEL": "Annulla", "S_DL_START": "Scarica", "S_DL_CANCEL": "Annulla lo scaricamento",
		"S_DL_ASK":    "Il modello «%s» non è scaricato (%s). Iniziare lo scaricamento?",
		"S_NOT_FOUND": "niente",   "S_AUTHOR_HTML": "<p style=\"font-size:15px;letter-spacing:2px\"><b>Vitalii Yemets</b></p>" +
			"<p>Autore e sviluppatore di {app} — uno strumento di dettatura locale per Windows: la voce diventa testo proprio dov'è il cursore, senza cloud e senza abbonamenti.</p>" +
			"<p>Il progetto è aperto: codice sorgente, build e ultime release stanno su GitHub.</p>" +
			"<ul>" +
			"<li>Repository: <span class=\"lnk\" onclick=\"appRepoLink()\">github.com/Vitalii-Yemets/holdtotype</span></li>" +
			"<li>Profilo dell'autore: <span class=\"lnk\" onclick=\"appAuthorLink()\">github.com/Vitalii-Yemets</span></li>" +
			"</ul>" +
			"<p>Hai trovato un bug o hai un'idea — apri una issue nel repository.</p>",
		"S_HELP_HTML": "<p class=\"wh\" id=\"s-what\">Che cos'è</p>" +
			"<p>Parli e le parole compaiono dove lampeggia il cursore. Come se le avessi scritte tu, solo più in fretta.</p>" +
			"<p class=\"hdim\">Funziona così. Fai clic in un campo dove di solito scrivi: un'e-mail, una chat, un campo di ricerca, un documento. Tieni premuti due tasti e dici una frase con la tua voce di sempre. Li rilasci. Un secondo dopo la frase è nel campo. Non serve passare a un'altra finestra né copiare nulla: l'app funziona sopra qualsiasi programma e aspetta i suoi tasti in background.</p>" +
			"<p class=\"hdim\">Tutto il lavoro lo fa il tuo computer. La voce non viene salvata: vive qualche secondo in memoria, diventa testo e sparisce. L’app va su internet solo quando scarichi un modello, il modello di traduzione o un pacchetto linguistico, cerchi un modello su Hugging Face e quando controlla se è uscita una nuova versione; il controllo si può disattivare. Il resto passa in rete solo se hai scelto tu un server esterno per il riconoscimento, la post-elaborazione o la traduzione dei sottotitoli.</p>" +
			"<p class=\"hdim\">Più avanti incontrerai spesso la parola «modello». È semplicemente un file che sa capire il parlato. Si scarica una volta e resta in una cartella accanto all'app; più è grande, meglio sente e più lentamente lavora. I modelli si scaricano, si tolgono dalla memoria e si eliminano nella scheda «Modelli»; nelle schede «Lingue», «Post-elaborazione» e «Sottotitoli e traduzione» si scelgono solo tra quelli installati.</p>" +
			"<p class=\"wh\" id=\"s-flow\">Che cosa succede quando rilasci i tasti</p>" +
			"<div class=\"hflow\">" +
			"<span>registrazione</span><em>→</em><span>riconoscimento</span><em>→</em><span>sostituzioni</span><em>→</em><span>comandi</span><em>→</em><span>traduzione</span><em>→</em><span>modifica</span><em>→</em><span>inserimento</span>" +
			"</div>" +
			"<p>Di solito ci vogliono uno o due secondi, e non c'è bisogno di conoscere i passaggi. Ma se un giorno il testo esce diverso da come te lo aspettavi, questa catena ti aiuta a capire chi l'ha cambiato.</p>" +
			"<ul>" +
			"<li><b>Registrazione.</b> Finché tieni premuti i tasti, l'app ascolta il microfono. Ignora le pressioni troppo brevi, così un tasto sfiorato per sbaglio non avvia una dettatura.</li>" +
			"<li><b>Riconoscimento.</b> La voce diventa lettere. Se ne occupa un modello. Per il russo di solito lavora GigaAM, per il polacco Parakeet, per la maggior parte delle altre lingue Nemotron, e Whisper si occupa delle lingue restanti e della traduzione; sono solo nomi, e non è necessario sceglierli a mano.</li>" +
			"<li><b>Sostituzioni.</b> Il tuo elenco personale «sentito → voluto». Se il modello si ostina a scrivere «git hub» invece di «GitHub», lo correggi una volta e da lì in poi si sistema da solo.</li>" +
			"<li><b>Comandi.</b> Alcune frasi funzionano come pulsanti. Di' «nuova riga» e il testo va a capo, senza che quelle parole finiscano nel campo.</li>" +
			"<li><b>Traduzione.</b> Se l'hai attivata, parli in una lingua e il testo arriva in un'altra.</li>" +
			"<li><b>Modifica.</b> Un passaggio facoltativo. Un secondo modello dà una ripulita al testo: toglie gli «ehm» e i «cioè», mette le virgole, dà alla frase un tono formale.</li>" +
			"<li><b>Inserimento.</b> Il testo arriva nel campo. Quello che avevi negli appunti prima della dettatura torna al suo posto.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Mentre succede tutto questo, in fondo allo schermo si vede una barra sottile con il nome del passaggio in corso. Così capisci subito che l'app è al lavoro e non bloccata.</p>" +
			"<p class=\"hdim\">Se i modelli sono stati scaricati dalla memoria, con un pulsante o dopo un periodo di inattività, la registrazione parte comunque subito alla pressione, e il riconoscimento avviene appena il modello è caricato: intanto la barra mostra il caricamento, e il testo arriva qualche secondo più tardi del solito.</p>" +
			"<p class=\"wh\" id=\"s-first\">Il primo avvio</p>" +
			"<p>Al primo avvio l'app ti accompagna in tre passaggi. Ci vuole un minuto, e poi puoi dettare.</p>" +
			"<ul>" +
			"<li><b>In che lingua detterai.</b> La domanda più importante: in base alla risposta l'app sceglie da sola un modello adatto e lo scarica in background, con l'avanzamento visibile. Se questa lingua è diversa da quella della finestra, lì stesso compare una riga per cambiare anche la lingua dell'interfaccia.</li>" +
			"<li><b>Prova.</b> La scorciatoia da tastiera (per impostazione predefinita Ctrl e il tasto Windows; per cambiarla, premi quello che ti viene comodo tenere con una mano), il microfono con un indicatore di livello dal vivo e un campo dove dettare una frase di prova. Se l'indicatore non si muove mentre parli, è scelto il microfono sbagliato. Il campo si anima non appena il modello è pronto.</li>" +
			"<li><b>Fatto.</b> L'interruttore «Avvia con Windows», e la procedura guidata è conclusa.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Puoi saltare qualsiasi passaggio e tornarci più tardi: tutto si trova anche nelle impostazioni. Il modello continua a scaricarsi in background anche se passi oltre o chiudi la procedura guidata prima che abbia finito. Se vuoi rifare la procedura guidata, avvia l'app aggiungendo <code>-wizard</code>. Dopo un aggiornamento non ricompare.</p>" +
			"<p class=\"wh\" id=\"s-overlay\">La barra in fondo allo schermo</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hpill\"><span class=\"hdot\"></span><span>Parla…</span><span class=\"hbars\"><i style=\"height:6px\"></i><i style=\"height:13px\"></i><i style=\"height:9px\"></i><i style=\"height:16px\"></i><i style=\"height:7px\"></i><i style=\"height:12px\"></i></span><span>✕</span></div>" +
			"<div class=\"hcap\">così l'app ti fa vedere che ti sente</div>" +
			"</div>" +
			"<p>Mentre detti, è l'unica cosa che si vede sullo schermo. La barra è piccola, non cattura il mouse e non intralcia il lavoro: ti racconta semplicemente che cosa sta succedendo in questo momento alla tua frase.</p>" +
			"<ul>" +
			"<li><b>«Parla…»</b> È in corso la registrazione. Le colonnine accanto saltano al ritmo della voce. Se restano ferme, non ti si sente, e non ha senso continuare a parlare.</li>" +
			"<li><b>«Riconoscimento…»</b> Hai rilasciato i tasti e il modello è al lavoro. Di solito uno o due secondi. La primissima dettatura dopo l'avvio dura di più: in quel momento il modello si sta caricando in memoria.</li>" +
			"<li><b>«Traduzione…»</b> È in corso la traduzione.</li>" +
			"<li><b>«Modifica: Cleanup (1/2)»</b> Il testo lo sta correggendo il secondo modello. Si vede quale istruzione è in corso e quante sono in tutto.</li>" +
			"<li><b>«Inserito: 128 caratteri»</b> Fatto, il testo è già nel campo. La barra si spegne da sola dopo un paio di secondi.</li>" +
			"<li><b>La crocetta.</b> Hai cambiato idea? Cliccala in qualsiasi fase. La registrazione viene scartata e nel campo non arriva nulla.</li>" +
			"</ul>" +
			"<p class=\"hdim\">La barra si può spegnere, mettere in qualsiasi angolo, legare al cursore o semplicemente trascinare con il mouse dove non dà fastidio. Lo trovi nella scheda «Controlli e comportamento».</p>" +
			"<p class=\"wh\" id=\"s-state\">La schermata «Stato»</p>" +
			"<p>Questa schermata risponde a una sola domanda: puoi dettare proprio adesso? Se no, ti dice perché e ti dà un pulsante che porta dove lo si sistema. Il primo blocco è «Riepilogo»: se si può dettare, i sottotitoli, la versione, la memoria e le statistiche. Ogni salto nella finestra delle impostazioni, che sia un pulsante, una freccia o una targhetta, apre la scheda giusta ed evidenzia per un paio di secondi il punto in cui porta, come la ricerca nelle impostazioni evidenzia ciò che trova.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hcard\"><span class=\"hled\"></span><div class=\"ht\"><b>Pronto a dettare</b><span>tieni premuto e parla — il testo arriva dov'è il cursore</span></div><span class=\"hkey\">ctrl</span><span style=\"color:var(--dim)\">+</span><span class=\"hkey\">win</span></div>" +
			"<div class=\"hcap\">il quadratino verde vuol dire che l'app è in ascolto dei suoi tasti</div>" +
			"</div>" +
			"<p>Il riquadro in alto può essere di tre tipi. <b>Verde</b>: va tutto bene, e accanto c'è un promemoria dei tasti. <b>Giallo</b>: hai spento l'app dalla sua icona nell'area di notifica, vicino all'orologio, e i tasti non fanno nulla finché non premi «Accendi» lì stesso, nel riquadro. <b>Rosso</b>: le impostazioni si contraddicono. È scelto il riconoscimento su un altro computer, ma l'indirizzo non è indicato. Sulla scheda rossa il pulsante «Apri le impostazioni del server» porta alla scelta del server nella scheda «Sistema».</p>" +
			"<p>Più sotto c'è quello che di solito si guarda di sfuggita:</p>" +
			"<ul>" +
			"<li><b>Sottotitoli.</b> Il riquadro subito sotto quello in alto: se i sottotitoli sono spenti, stanno caricando il modello, sono attivi o si stanno riavviando, con il modello e come arriva il testo, la loro scorciatoia se è impostata, un pulsante che li avvia o li ferma e una freccia verso la scheda «Sottotitoli e traduzione». Sotto ci sono gli interruttori «Traduzione» e «Salva la trascrizione» e tre piccole schede di disposizione, gli stessi della scheda «Sottotitoli e traduzione»: su due righe, su due colonne o solo traduzione. Finché l'interruttore «Salva la trascrizione» è attivo, ciò che si sente e la sua traduzione vengono scritti in file di testo. Ha effetto subito, anche mentre i sottotitoli sono attivi. Il pulsante «Avvia manualmente» avvia i sottotitoli da qui; se non hanno una scorciatoia propria, al suo posto c’è il pulsante «Assegna…», che ne assegna una. Quando i sottotitoli ascoltano programmi scelti o anche il microfono, la riga sotto il titolo li nomina — «ascoltano Zoom Meetings e il microfono» — e quando nessuno dei programmi scelti riproduce audio, dice che cosa aspettano i sottotitoli.</li>" +
			"<li><b>Versione.</b> Il numero di versione e il pulsante «Controlla», che chiede se è uscita una versione più recente. Se sì, l’app lo dice proprio qui.</li>" +
			"<li><b>Memoria.</b> Quanta ne resta libera, quale modello c'è dentro adesso e quanto pesano tutti i modelli su disco. Il pulsante «Libera» svuota la memoria subito, per esempio prima di un gioco pesante. La dettatura successiva non va persa: la registrazione parte subito, il modello si carica nel frattempo e il testo arriva qualche secondo dopo.</li>" +
			"<li><b>Statistiche.</b> Il riquadro sotto versione e memoria: quante parole e dettature oggi e nel periodo scelto, quanto tempo ha fatto risparmiare quel periodo alla tua velocità di digitazione e, sotto i numeri, le barre delle parole del periodo. Il periodo si sceglie con i pulsanti nell'intestazione del riquadro: «Settimana», «Mese», «Trimestre», «Semestre», «Anno», «Da sempre» e «Personalizzato»; è la stessa scelta della scheda «Statistiche» e il programma la ricorda. «Personalizzato» apre la scheda, dove si fissano le date. Prima della prima dettatura contiene una sola riga che dice cosa comparirà qui. La freccia apre la scheda «Statistiche».</li>" +
			"<li><b>Impostazioni rapide.</b> Cinque riquadri con le cose più usate: microfono, lingua, barra, suono e avvio con Windows. Mostrano com'è impostato adesso, e la freccia porta alla scheda dove si cambia. Qui di proposito non ci sono interruttori, così non tocchi niente per sbaglio.</li>" +
			"<li><b>Modelli.</b> Che cosa è installato, che cosa sta lavorando in questo momento, di quali lingue si occupa ciascuno e che cosa sta semplicemente su disco.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-system\">La scheda «Sistema»</p>" +
			"<p>L'aspetto dell'app, i suoi rapporti con Windows e qualche pulsante di servizio. Di solito ci si passa una volta all'anno.</p>" +
			"<p class=\"hsub\">Come appare l'app</p>" +
			"<p>Tre righe: lingua dell'interfaccia, design e colore. Sul funzionamento non influiscono per niente.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Lingua dell'interfaccia</td><td>La lingua della finestra delle impostazioni e delle scritte sulla barra. Con la lingua di dettatura non ha niente a che fare: la finestra può essere in italiano mentre detti in inglese.</td></tr>" +
			"<tr><td>Design</td><td>L'aspetto generale. Sono sette: «Editor» (predefinito: grigio scuro con blu), «Fluent» (come le Impostazioni di Windows 11), «Studio» (grafite con arancione, quasi senza angoli arrotondati), «Morbido» (lilla chiaro, arrotondato), «Documento» (carta con blu), «Neon» (viola con una sfumatura dal rosa al turchese) e «Terminale» (lettere verdi su nero, parentesi quadre attorno ai pulsanti). Tutti e sette usano lo stesso carattere, IBM Plex Mono. Si sceglie con una scheda: ognuna mostra una piccola finestra in quel design e il suo nome, e la finestra delle impostazioni cambia subito.</td></tr>" +
			"<tr><td>Colore</td><td>Una tinta solo per «Terminale»: verde, ambra, blu, rosa. Dello stesso colore diventano anche la barra e l'icona nell'area di notifica. Gli altri design hanno colori propri, e la riga si nasconde.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Avvio e aggiornamenti</p>" +
			"<p>Qui decidi se l'app parte insieme al sistema e se tiene d'occhio le nuove versioni.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Avvia con Windows</td><td>L'app si avvia quando accedi al sistema e aspetta i tuoi tasti. È una normale voce nell'avvio automatico, uguale a quella che potresti aggiungere tu stesso.</td></tr>" +
			"<tr><td>Controlla all'avvio</td><td>Una volta, all'avvio, l'app chiede se è uscita una versione più nuova. A parte lo scaricamento dei modelli, non va mai su internet. Se lo disattivi, le nuove versioni dovrai scoprirle da solo.</td></tr>" +
			"<tr><td>Aggiornamenti</td><td>Il pulsante «Cerca aggiornamenti» controlla subito. Se c’è una versione più recente, l’app la scarica e la installa sopra: impostazioni, modelli e cronologia restano dove sono.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Servizio</p>" +
			"<p>Tre pulsanti per quando qualcosa è andato storto.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Registro</td><td>Il pulsante «Apri il registro» apre il file in cui l’app annota cosa ha fatto: quale modello è partito, quanto è durato il riconoscimento, quando i modelli sono stati scaricati, dove è avvenuto un errore. Il motivo di solito è scritto a parole, non in codici. Il file non cresce all’infinito: il vecchio lascia posto al nuovo.</td></tr>" +
			"<tr><td>Rileggi config.json</td><td>Tutte le impostazioni stanno in un unico file di testo accanto all'app. Se l'hai modificato a mano o l'hai portato da un altro computer, questo pulsante carica le modifiche senza riavvio.</td></tr>" +
			"<tr><td>Ripristina le impostazioni</td><td>Riporta tutto com'era dopo l'installazione. I modelli scaricati e la cronologia restano al loro posto: si cancellano solo le impostazioni.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Server di riconoscimento</p>" +
			"<p>Il parlato lo elabora un piccolo programma a parte. Di solito sta accanto all'app, si avvia da solo e non devi pensarci. Ma può stare anche su un altro computer: per esempio su quello di casa, che ha una scheda grafica potente, mentre detti da un portatile leggero. Si sceglie con il segno su un riquadro.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"srccard on\"><h3 class=\"srchead\"><span class=\"hpick on\"></span>Su questo computer</h3><div class=\"sum\"><div class=\"sumrow\"><span class=\"sumk\">thread CPU</span><span class=\"sumv\">4</span></div><div class=\"sumrow\"><span class=\"sumk\">avvio automatico</span><span class=\"sumv\">attivo</span></div><div class=\"sumrow\"><span class=\"sumk\">porta</span><span class=\"sumv\">8910</span></div><div class=\"sumrow\"><span class=\"sumk\">file</span><span class=\"sumv off\">whisper-server.exe accanto all’app</span></div></div><div class=\"acts\"><button type=\"button\" class=\"mini\" tabindex=\"-1\">Modifica</button></div></div>" +
			"<div class=\"hcap\">il riquadro scelto è evidenziato</div>" +
			"</div>" +
			"<p>Il pulsante «Modifica» apre una finestra con quattro impostazioni. Hanno tutte valori predefiniti, e quasi sempre puoi lasciarle come sono.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Thread CPU</td><td>Quanti core del processore dedicare al riconoscimento. Più core vuol dire più velocità, ma solo fino a un certo punto: oltre non si guadagna nulla, e gli altri programmi cominciano a rallentare.</td></tr>" +
			"<tr><td>Avvia whisper-server automaticamente</td><td>L'app avvia il riconoscitore da sola. C'è un solo motivo per disattivarlo: lo avvii tu a mano e non vuoi che l'app intervenga.</td></tr>" +
			"<tr><td>Porta</td><td>Il numero con cui l'app parla con il riconoscitore all'interno del tuo stesso computer. Da fuori non si vede. Va cambiato solo se quel numero l'ha occupato un altro programma.</td></tr>" +
			"<tr><td>Percorso whisper-server</td><td>Dove si trova il riconoscitore. Si compila da sé. Scrivi il tuo solo se l'hai messo apposta da un'altra parte: altrimenti, appena sposti la cartella, la dettatura smette di partire.</td></tr>" +
			"</table>" +
			"<p>Il secondo riquadro ha una sola impostazione: l'indirizzo del computer in rete, per esempio <code>http://192.168.1.50:8080</code>. Tieni presente che in questo caso la voce registrata va su quella macchina e, con un indirizzo normale, viaggia senza cifratura. In una rete di casa va bene, ma via internet è meglio non lavorare così. Il pulsante «Prova connessione» di questa scheda controlla che l’altro computer risponda.</p>" +
			"<div class=\"hbad\">Se è scelto «Su un altro computer» ma l'indirizzo non è stato scritto, e la tua lingua è affidata a Whisper, la dettatura non funzionerà. L'app te lo segnala con un riquadro rosso su «Stato», un segno rosso accanto a «Sistema» e una riga in fondo alla finestra.</div>" +
			"<p class=\"wh\" id=\"s-library\">La scheda «Modelli»</p>" +
			"<p>Qui sono raccolti tutti i modelli dell'app: quelli già sul computer e quelli che si possono scaricare. Nelle altre schede il modello si sceglie solo tra quelli installati.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Modelli installati</td><td>Ogni modello è una riga: il nome, a cosa serve adesso, precisione e velocità, la dimensione. Un modello in memoria porta la targhetta «in memoria» e un’icona per scaricarlo: su un modello di riconoscimento scarica il riconoscimento, su un modello editor solo quel modello. La croce elimina un modello, ma prima l’app chiede, e la domanda dice cosa succederà dopo. Un modello che non serve da nessuna parte viene semplicemente eliminato. Le lingue che un modello serviva passano al modello di «Auto»; se questo non è sul computer, la domanda avverte che la dettatura in quelle lingue non funzionerà finché non lo scarichi. Se si elimina il modello di «Auto» stesso, «Auto» passa a un altro modello installato, e se non ce n’è, la dettatura non funzionerà finché non ne scarichi uno nuovo. Un modello non usato mostra una targhetta che porta dove lo si attiva.</td></tr>" +
			"<tr><td>Modelli da scaricare</td><td>Modelli di riconoscimento per la dettatura e i sottotitoli, modelli di traduzione dei sottotitoli e il modello Horizon Punctuation Small, che trova la fine della frase per «Tradurre frasi intere». Un modello di traduzione mostra quanta memoria della scheda grafica occupa e se entra nella tua; quello che non entra non si può scaricare. La targhetta «Condizioni d’uso» apre le condizioni proprio di quel modello. La freccia scarica un modello, la croce annulla lo scaricamento; un modello scaricato passa in «Modelli installati».</td></tr>" +
			"<tr><td>Ricerca su Hugging Face</td><td>Modelli editor per la post-elaborazione. Scrivi un nome e premi Invio o la lente; la croce cancella la ricerca. Un modello scaricato compare tra quelli installati, e si attiva nella scheda «Post-elaborazione».</td></tr>" +
			"<tr><td>Modello proprio</td><td>Se hai un modello di riconoscimento tuo, mettilo nella cartella dei modelli e riavvia l’app: comparirà negli elenchi delle lingue che capisce. Il pulsante «Apri la cartella» apre la cartella dei modelli; il blocco mostra anche quali file servono per Whisper e per sherpa-onnx.</td></tr>" +
			"<tr><td>Scaricare i modelli quando inattivi</td><td>Se per il tempo scelto — 5, 10 o 30 minuti o un'ora — non ci sono stati né dettatura né sottotitoli, il programma scarica dalla memoria tutti i modelli caricati: il riconoscimento e il modello editor. È lo stesso del pulsante «Libera» su «Stato»: la dettatura successiva viene registrata subito, il modello si carica nel frattempo e il testo arriva qualche secondo dopo. Di base i modelli restano caricati.</td></tr>" +
			"<tr><td>Controlla i modelli installati</td><td>Confronta i file scaricati con le somme di riferimento. Torna utile se la connessione è caduta durante lo scaricamento; un modello danneggiato va eliminato e scaricato di nuovo.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-mic\">La scheda «Microfono»</p>" +
			"<p>Più della metà delle dettature fallite non dipende dal modello né dalle impostazioni, ma dal microfono: se ne ascolta uno sbagliato, oppure ti si sente appena. In questa scheda c'è tutto per verificarlo in mezzo minuto.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Microfono</td><td>Quale dispositivo ascoltare. L'opzione «Predefinito di sistema» significa «quello scelto in Windows»: comodo se a volte usi le cuffie e a volte no, perché l'app segue il sistema da sola.</td></tr>" +
			"<tr><td>Aggiorna l'elenco</td><td>Serve se hai collegato le cuffie dopo aver avviato l'app: l'elenco viene riletto.</td></tr>" +
			"<tr><td>Livello d'ingresso</td><td>Un indicatore dal vivo. Di' qualcosa: le colonnine devono muoversi in modo evidente. Se non si muovono, il microfono è disattivato in Windows oppure è scelto quello sbagliato.</td></tr>" +
			"<tr><td>Controlla il microfono</td><td>Tre secondi di registrazione e un verdetto in parole semplici: se il volume basta, se c'è distorsione (quando il suono «gracchia» perché il microfono è troppo vicino) e se si sente davvero una voce. Si avvia con il pulsante «Prova».</td></tr>" +
			"<tr><td>Segnali acustici</td><td>Un breve suono all'inizio e alla fine della registrazione. Utile soprattutto se hai spento la barra: così almeno senti che la registrazione è partita.</td></tr>" +
			"<tr><td>Suono del segnale</td><td>Quale suono, esattamente: voce di Windows, campanello, marimba e qualche altro. Il pulsante accanto riproduce quello scelto, così non devi indovinarlo dal nome.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-hist\">La scheda «Cronologia»</p>" +
			"<p>La cronologia è l'elenco di quello che hai dettato. Solo il testo: la voce non viene salvata mai, da nessuna parte. Per impostazione predefinita è disattivata, ed è una scelta voluta: nelle dettature finiscono spesso cose personali.</p>" +
			"<p>Conviene attivarla se ti è capitato almeno una volta qualcosa del genere: hai incollato il testo nella finestra sbagliata ed è andato perso; devi ripetere una frase lunga; vuoi ritrovare quello che hai dettato ieri e inviarlo di nuovo.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Per quanto conservare</label><span class=\"hnum\"><span class=\"hfld\">7</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span><span class=\"hfld\">giorni</span></div>" +
			"<div class=\"hrow\"><label>Quante voci conservare</label><span class=\"hnum\"><span class=\"hfld\">200</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span></div>" +
			"<div class=\"hcap\">la durata si può impostare in minuti, ore o giorni, con qualsiasi numero</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Conservare la cronologia delle dettature</td><td>L'interruttore principale. Se lo spegni, le nuove voci smettono di comparire e quelle vecchie vengono cancellate.</td></tr>" +
			"<tr><td>Per quanto conservare</td><td>Dopo quanto tempo una voce sparisce da sola. Puoi mettere cinque minuti, se la cronologia ti serve solo per quando il testo finisce nel posto sbagliato, oppure trenta giorni.</td></tr>" +
			"<tr><td>Quante voci conservare</td><td>Un secondo limite, per numero. Funziona insieme al primo: vale quello che si raggiunge prima. Con «7 giorni e non più di 50», la cinquantunesima voce spinge fuori la più vecchia, anche se la settimana non è ancora passata.</td></tr>" +
			"<tr><td>Non registrare mai da questi programmi</td><td>Un elenco di eccezioni. Quello che detti in queste finestre (la banca, un gestore di password, la chat di lavoro) non finisce nella cronologia, mentre la dettatura funziona come sempre. Puoi scegliere il programma dall'elenco delle finestre aperte, senza andare a cercare il nome del file. Il pulsante «Aggiungi un programma» apre una finestra: scrivi il nome del programma, per esempio keepass.exe, o sceglilo tra quelli aperti in questo momento.</td></tr>" +
			"</table>" +
			"<p>Con ogni voce puoi fare quattro cose. <b>Copia</b>: il testo va negli appunti. <b>Incolla</b>: l'app ti chiede di indicarle dove. Fai clic sul campo che vuoi, in qualsiasi programma, e il testo arriva lì. <b>Elimina</b>: toglie quella sola voce. <b>Cerca</b>: la ricerca guarda sia nel testo sia nel nome del programma. Il pulsante «Svuota» cancella tutto in una volta, e per questo chiede conferma.</p>" +
			"<p class=\"hdim\">A destra di ogni voce c'è scritto quando sparirà, per esempio «fino al 7 set», e l'ultimo giorno questa scritta diventa gialla.</p>" +
			"<p class=\"wh\" id=\"s-dict\">La scheda «Controlli e comportamento»</p>" +
			"<p>Come parte la dettatura e come il testo arriva nel campo. Ci si viene quando qualcosa non va come vorresti: i tasti sono scomodi, il testo non compare, Invio si preme da solo.</p>" +
			"<p class=\"hsub\">Tasti</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Scorciatoia da tastiera</td><td>Premi «Cambia…» e tieni premuta la combinazione che ti è comoda. L'app intercetta questa combinazione in tutto il sistema, quindi non sceglierne una già occupata, come Ctrl+C. Le combinazioni con il tasto Windows sono quelle occupate più di rado. Una lingua può avere anche una scorciatoia propria, assegnata nella scheda «Lingue».</td></tr>" +
			"<tr><td>Modo</td><td>Con «tenere premuto» registra finché tieni premuti i tasti: li rilasci e la frase passa all'elaborazione. Con «interruttore» la prima pressione avvia la registrazione e la seconda la ferma. Il secondo modo è comodo per i monologhi lunghi, quando la mano si stanca di tenere i tasti.</td></tr>" +
			"<tr><td>Ferma al silenzio</td><td>Solo in modo «interruttore». Quando hai già detto qualcosa, una pausa lunga quanto quella impostata in «Pausa prima di fermare, ms» chiude la registrazione da sola, come se premessi di nuovo la scorciatoia, e la barra mostra «Fermato dal silenzio». Non si ferma mai prima delle tue prime parole, quindi dopo aver premuto puoi raccogliere le idee con calma; se non dici niente, il limite «Registrazione max, s» la chiude comunque. Con «Premi Invio dopo l'inserimento (invio auto)» attivo, una pausa invia il messaggio, quindi scegli una pausa più lunga.</td></tr>" +
			"<tr><td>Registrazione min, ms</td><td>Sotto quale durata una pressione conta come accidentale. Se sfiori i tasti per una frazione di secondo, l'app non fa nulla invece di inserire un pezzo di parola.</td></tr>" +
			"<tr><td>Registrazione max, s</td><td>Una protezione contro un tasto dimenticato: la registrazione si interrompe da sola invece di registrare il vuoto per mezz'ora.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Come viene inserito il testo</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Premi Invio dopo l'inserimento (invio auto)</td><td>Il testo non viene solo inserito, ma inviato subito: il messaggio parte, la ricerca si avvia. In un'app di messaggistica ti risparmia un gesto; in un'e-mail o in un documento quasi sicuramente darà fastidio.</td></tr>" +
			"<tr><td>Ripristina appunti dopo l'inserimento</td><td>L'inserimento passa dagli appunti, e l'app rimette lì quello che c'era: un'immagine, un file, un pezzo di testo copiato. Lascialo attivo se copi spesso qualcosa e non vuoi perderlo.</td></tr>" +
			"<tr><td>Digitazione carattere per carattere</td><td>Invece di incollare il testo in un colpo solo, l'app lo digita come se scrivessi tu. È più lento, ma ti toglie dai guai dove non si può incollare dagli appunti: alcuni moduli bancari, i terminali, i programmi vecchi.</td></tr>" +
			"<tr><td>Ritardo prima di inserire</td><td>Una breve pausa prima di consegnare il testo alla finestra. Serve di rado: capita che un programma non faccia in tempo a ricevere il testo e l'inizio della frase vada perso.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Avviso a schermo</p>" +
			"<p>Qui decidi se mostrare la barra e dove esattamente.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Mostra la barra</td><td>Spegnila se ti dà fastidio o se ti bastano i segnali acustici.</td></tr>" +
			"<tr><td>Dove mostrare la barra</td><td>Uno schema dello schermo con nove posizioni: fai clic sull'angolo dove la barra non darà fastidio.</td></tr>" +
			"<tr><td>Al cursore</td><td>La barra compare accanto al punto in cui stai dettando. Se il programma non dice dove si trova il cursore, compare accanto al puntatore del mouse.</td></tr>" +
			"<tr><td>Posto tuo</td><td>Puoi semplicemente trascinare la barra con il mouse, e ricorderà quel punto.</td></tr>" +
			"<tr><td>Schermo</td><td>Su quale monitor mostrarla, se ne hai più di uno.</td></tr>" +
			"<tr><td>Mostrare il testo riconosciuto</td><td>Dopo l'inserimento la barra mostra la frase stessa invece del numero di caratteri. Comodo per controllare, ma la frase la vede chiunque guardi il tuo schermo.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-models\">La scheda «Lingue»</p>" +
			"<p>Qui dici in che lingua detterai, e l'app decide con che cosa riconoscerla. I modelli sono diversi: alcuni veloci, altri precisi, altri ancora conoscono lingue rare.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Lingua del parlato</td><td>La lingua in cui parli. Se ne parli più di una, scegli «Auto»: il modello la riconosce da solo, anche se un po' più lentamente e con un po' meno precisione rispetto a quando la lingua è indicata direttamente.</td></tr>" +
			"<tr><td>Quale modello per quale lingua</td><td>Fai clic su una lingua e si apre l'elenco dei modelli installati che la conoscono, con una valutazione di velocità e precisione e la memoria che richiedono. Se il modello consigliato non è ancora scaricato, compare per ultimo: attivalo e l'app ti proporrà di scaricarlo. Gli altri modelli si scaricano nella scheda «Modelli». Così una lingua può tenere un modello veloce mentre un'altra ne riceve uno preciso. La riga a parte «Auto» è comune: il suo modello serve tutte le lingue che non ne hanno uno proprio, e nell'elenco queste compaiono in grigio. È anche quella che capisce quale lingua si sta parlando quando la lingua del parlato non è impostata.</td></tr>" +
			"<tr><td>Scorciatoia propria</td><td>Dentro una lingua aperta c’è posto per una combinazione di tasti tutta sua. Tienila premuta e la dettatura avviene in quella lingua con il suo modello, le sue sostituzioni e le sue regole, qualunque sia la lingua del parlato impostata; la scorciatoia principale mantiene la lingua scelta sopra. Così si detta in inglese con una combinazione e nella propria lingua con un’altra, senza aprire le impostazioni. Durante la registrazione la barra mostra il codice della lingua. Una combinazione non può ripetere quella principale né quella di un’altra lingua.</td></tr>" +
			"</table>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Russo<span class=\"hs\">GigaAM v3 · precisione 5 su 5 · velocità 5 su 5 · 232 MB</span></label><span class=\"hchip\"><i></i>attiva</span></div>" +
			"<div class=\"hrow\"><label>Inglese<span class=\"hs\">come il rilevamento automatico · Nemotron 3.5</span></label><button class=\"hbtn\">Scegli</button></div>" +
			"<div class=\"hcap\">si vede quale modello si occupa di ogni lingua e quanto costa in velocità e spazio su disco</div>" +
			"</div>" +
			"<p class=\"hsub\">Traduzione</p>" +
			"<p>Alcuni modelli non si limitano a trascrivere il parlato, ma lo traducono subito: parli in una lingua e nel campo arriva il testo in un'altra. A tradurre è Whisper: in inglese con la sua funzione di traduzione integrata, nelle altre lingue indicandogli la lingua di uscita come se fosse quella del parlato; tra lingue molto lontane la qualità è irregolare. Se il modello scelto non sa tradurre, accanto all'interruttore compare una riga arancione: se Whisper è installato, la barra proporrà di usarlo per tradurre, altrimenti il testo resterà nella lingua del parlato.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Cambiare la lingua di uscita del testo</td><td>Attiva la traduzione.</td></tr>" +
			"<tr><td>Lingua di uscita del testo predefinita</td><td>In quale lingua tradurre se non ne hai scelta un'altra durante la dettatura stessa.</td></tr>" +
			"<tr><td>Chiedere la lingua di uscita del testo</td><td>Puoi non chiedere e tradurre sempre nella lingua predefinita. Puoi chiedere ogni volta: dopo la dettatura, sulla barra compaiono pulsanti con le lingue. Oppure puoi chiedere con un timeout: gli stessi pulsanti, ma se non ne premi uno in tempo, si usa la lingua predefinita. La riga «Timeout, s» indica quanti secondi la barra aspetta una scelta prima di prendere la lingua predefinita.</td></tr>" +
			"<tr><td>Lingue nel dialogo</td><td>Quali lingue offrire con questi pulsanti. Lasciane due o tre che usi davvero, altrimenti scegliere richiederà più tempo che parlare.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-rules\">La scheda «Regole»</p>" +
			"<p>Tre elenchi che correggono il testo in automatico, ancora prima che arrivi nella finestra. Sono tutti e tre facoltativi: l'app funziona benissimo anche senza.</p>" +
			"<p class=\"hsub\">Punteggiatura e maiuscole</p>" +
			"<p>Da dove arrivano nel testo i punti, le virgole e le maiuscole. Le opzioni sono tre: <b>dal modello</b> (li mette come li ha sentiti; veloce e di solito sufficiente), <b>dal modello editor</b> (i segni li aggiunge un secondo modello; più curato, ma ogni dettatura dura qualche secondo in più) e <b>togliere</b> (il testo esce tutto di fila, senza segni; serve di rado, per esempio per un campo di ricerca).</p>" +
			"<p class=\"hsub\">Dizionario</p>" +
			"<p>Un elenco di parole che di solito il modello non conosce: cognomi, nomi di aziende, termini tecnici. Non è un ordine «scrivi così», ma un suggerimento: quando sente qualcosa di simile, il modello sceglie più volentieri la tua versione.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hchips\"><span class=\"hchip\">GitHub</span><span class=\"hchip\">Docker</span><span class=\"hchip\">Kubernetes</span><span class=\"hchip\">HoldToType</span></div>" +
			"<div class=\"hcap\">le parole si aggiungono una alla volta e restano come etichette separate</div>" +
			"</div>" +
			"<p class=\"hdim\">Il dizionario lo leggono solo i modelli Whisper. Nemotron, Parakeet, GigaAM e gli altri modelli non accettano suggerimenti di alcun tipo: per loro lo strumento è l'elenco delle sostituzioni più sotto. L'insieme di parole predefinito cambia insieme alla lingua, finché non scrivi il tuo.</p>" +
			"<p class=\"hsub\">Sostituzioni dopo il riconoscimento</p>" +
			"<p>Anche questo è un elenco di parole, ma funziona in un altro modo: non è più un suggerimento, è una garanzia. Quello che compare a sinistra diventa quello che c'è a destra. Ogni sostituzione ha tre impostazioni: <b>Solo parole intere</b> (così «pane» non toccherà «panettone», che di solito è proprio ciò che vuoi), <b>Distingui le maiuscole</b> (così «Rosa» e «rosa» contano come parole diverse) e <b>Lingua della regola</b> (la sostituzione scatta solo quando detti in quella lingua).</p>" +
			"<p class=\"hsub\">Comandi vocali</p>" +
			"<p>Frasi che non finiscono nel testo, ma eseguono un'azione. L'a capo, il nuovo paragrafo e un tuo testo vengono riconosciuti come parole intere in qualsiasi punto della frase. L'annullamento e i comandi di forma agiscono solo alla fine della dettatura, la cancellazione solo se detta da sola. Un comando di forma detto da solo vale per la dettatura successiva, e la barra mostra «Prossima frase: …».</p>" +
			"<ul>" +
			"<li><b>«nuova riga»</b>: andare a capo;</li>" +
			"<li><b>«nuovo paragrafo»</b>: lasciare una riga vuota tra i paragrafi;</li>" +
			"<li><b>«annulla»</b>: scartare la frase e non inserire nulla;</li>" +
			"<li><b>«cancella questo»</b>: cancellare ciò che il programma ha inserito per ultimo;</li>" +
			"<li><b>«come titolo»</b>: mettere un segno davanti alla frase, # di default, e una riga vuota dopo;</li>" +
			"<li><b>«come elenco»</b>: dividere la frase alle virgole, ai punti e virgola e alla parola «e» in righe che iniziano con un trattino;</li>" +
			"<li><b>«con maiuscola»</b>: iniziare la frase con la maiuscola;</li>" +
			"<li><b>«tra virgolette»</b>: mettere la frase tra virgolette;</li>" +
			"<li><b>«senza punto»</b>: togliere il punto finale;</li>" +
			"<li><b>un tuo comando</b>: inserire un testo pronto, come una firma, un indirizzo o una risposta di rito.</li>" +
			"</ul>" +
			"<p>La cancellazione toglie solo ciò che il programma stesso ha inserito per ultimo, e solo se da allora non hai scritto né cliccato, la finestra è la stessa, il testo non andava a capo, non è stato inviato con Invio e non sono passati più di cinque minuti. Il testo che c'era già nella finestra non viene mai toccato.</p>" +
			"<p class=\"hdim\">Il pulsante «Aggiungi una parola» apre un campo in cui si possono scrivere più parole insieme, separate da virgole; quelle già nel dizionario vengono saltate. «Aggiungi una sostituzione» apre una finestra in cui si scrive ciò che si sente e ciò che deve risultare, e si scelgono i tre interruttori. «Aggiungi un comando» apre una finestra con la frase, un’azione da un elenco e, per un comando proprio, il testo che inserirà.</p>" +
			"<p class=\"wh\" id=\"s-post\">La scheda «Post-elaborazione»</p>" +
			"<p>La post-elaborazione è un secondo modello che riscrive il testo riconosciuto secondo una tua istruzione. Per esempio: «togli gli intercalari e le ripetizioni», «trasformalo in un'e-mail formale», «mettilo sotto forma di elenco». L'istruzione si scrive con parole normali e si chiama prompt.</p>" +
			"<p>Per impostazione predefinita è spenta, ed ecco perché: è l'unico passaggio che rallenta in modo evidente la dettatura. Invece di uno o due secondi, l'inserimento richiederà qualche secondo, e su un computer poco potente anche una decina.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Attiva la post-elaborazione</td><td>L'interruttore principale. Finché è spento, il resto della scheda non funziona, e il testo viene inserito così com'è stato riconosciuto.</td></tr>" +
			"<tr><td>Modello · Locale</td><td>Un editor che gira sul tuo computer. Dal computer non esce nulla, ma serve memoria: questi modelli pesano 1 GB o più. Il modello si sceglie da un elenco di quelli installati; cercarne e scaricarne un altro, o eliminare quello che non serve, si fa nella scheda «Modelli».</td></tr>" +
			"<tr><td>Modello · Server esterno</td><td>Invece del tuo modello, il testo viene inviato a un servizio esterno: OpenAI, Groq o un tuo server. Più veloce e più intelligente, ma il testo lascia il computer. La chiave di accesso è salvata cifrata, e il pulsante «Prova connessione» verifica che indirizzo e chiave funzionino. Il pulsante «Configura» apre una finestra con indirizzo, modello e chiave, e «Cancella» li cancella.</td></tr>" +
			"<tr><td>Prompt</td><td>Le tue istruzioni per l'editor. Quelli spuntati si applicano uno dopo l'altro, dall'alto in basso: prima, per esempio, la pulizia, poi lo stile formale. Se non è spuntato nulla, la post-elaborazione non fa nulla, e l'app te lo segnala con una riga gialla. Il pulsante «Aggiungi» apre una finestra in cui si scrivono il nome di un nuovo prompt e il suo testo.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">La voce non va mai al server esterno, solo il testo riconosciuto. Ma quello sì che esce, quindi attivalo con cognizione di causa.</div>" +
			"<p>Ogni prompt ha un <b>nome</b> (con quello compare sulla barra mentre lavora), il <b>testo dell'istruzione</b> in parole normali, una <b>scorciatoia propria</b> facoltativa (dettando con questa, la frase passa solo per questo prompt, saltando gli altri) e una <b>prova</b>: un campo dove puoi scrivere una frase e vedere che cosa ne esce, senza dettare nulla.</p>" +
			"<p class=\"wh\" id=\"s-subs\">La scheda «Sottotitoli e traduzione»</p>" +
			"<p>I sottotitoli trascrivono ciò che il computer riproduce — una chiamata, un video, una lezione — e mostrano le parole in una piccola finestra che resta sopra le altre. È lo stesso riconoscimento della dettatura, solo che il suono arriva dagli altoparlanti invece che dal microfono, e la dettatura continua a funzionare mentre i sottotitoli sono attivi. I suoni dell'app stessa non vengono trascritti.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"lays\"><div class=\"srccard lay on\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"188.50\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"91.83\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"2.92\" y=\"38.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"116.50\" y=\"36.50\" width=\"18\" height=\"4\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick on\"></span>su due righe</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"107.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"77.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"97.99\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"51.30\" width=\"58.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"130.67\" y=\"19.87\" width=\"92.53\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"30.35\" width=\"108.72\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"40.83\" width=\"69.40\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"51.30\" width=\"83.28\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"126.00\" y=\"15.00\" width=\"1.00\" height=\"42.08\" style=\"fill:var(--line)\"/><rect x=\"124.50\" y=\"28.59\" width=\"4\" height=\"18\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>su due colonne</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"30.35\" width=\"174.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"40.83\" width=\"203.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>solo traduzione</span></div></div>" +
			"<div class=\"hcap\">la finestra dei sottotitoli con traduzione: su due righe, su due colonne e solo traduzione</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Avvia i sottotitoli</td><td>Li avvia e li ferma. La riga accanto dice cosa succede: spenti, caricamento del modello, in ascolto o riconoscimento in riavvio. Lo stesso fanno il menu nell'area di notifica, una scorciatoia tutta loro e la croce sulla finestra.</td></tr>" +
			"<tr><td>Scorciatoia da tastiera</td><td>Avvia e ferma i sottotitoli da qualsiasi finestra. Non avvia mai una dettatura e non può ripetere un'altra scorciatoia.</td></tr>" +
			"<tr><td>Cosa ascoltare</td><td>«Tutto l'audio del computer»: i sottotitoli sentono tutto ciò che riproduce il computer, come prima. «Programmi scelti»: solo i programmi che attivi nell'elenco «Programmi con audio», per esempio una chiamata senza musica né notifiche. L'elenco mostra i programmi che hanno audio adesso e quelli scelti prima, anche se non sono avviati; ognuno con la sua icona, il suo stato — «riproduce audio», «in silenzio» o «non avviato» — e una barra del livello: viva per quelli attivati, spenta per quelli che suonano ma i sottotitoli non sentono. Si possono attivare più programmi insieme, e «Aggiorna» rilegge l'elenco. Si sceglie il programma intero, con tutti i suoi processi, quindi una singola scheda del browser non si può separare. Un programma avviato da uno di quelli scelti può essere sentito insieme a quest'ultimo: Windows fornisce l'audio di un programma insieme a quello dei programmi che ha avviato. Se nessuno dei programmi attivati riproduce audio e il microfono è spento, i sottotitoli aspettano e lo dicono, invece di passare da soli a tutto l'audio; i programmi che cominciano o smettono di suonare vengono presi senza riavvio. Se Windows non sa fornire l'audio di un singolo programma, questa scheda non è disponibile e i sottotitoli ascoltano tutto l'audio.</td></tr>" +
			"<tr><td>Sentire anche il mio microfono</td><td>Aggiunge all'audio scelto il microfono scelto per la dettatura; la dettatura continua a funzionare come sempre. La tua voce va dove va il resto dei sottotitoli: nella finestra dei sottotitoli, nella traduzione — anche verso un server di traduzione esterno, se è quello scelto — e nella trascrizione, se viene salvata. Usa le cuffie, altrimenti il microfono sentirà gli altri una seconda volta. Se il microfono non si apre, i sottotitoli proseguono senza e il registro dice perché. Finché il microfono si sente, i sottotitoli non aspettano i programmi in silenzio: la riga sotto il loro titolo dice che ascoltano il microfono e che i programmi scelti per ora tacciono.</td></tr>" +
			"<tr><td>Lingua del parlato</td><td>La lingua di ciò che ascolti, distinta dalla lingua di dettatura. Il modello è quello che la scheda «Lingue» assegna a quella lingua. Un modello in streaming scrive le parole mentre vengono dette, gli altri ogni frase dopo la sua fine. Un modello Whisper sul processore ha bisogno di molti secondi per frase, quindi il suo testo resta molto indietro rispetto al parlato; le frasi accumulate gli arrivano insieme ed escono come una sola riga. Se il modello di questa lingua non è installato o resterebbe molto indietro, accanto compare il pulsante «Apri «Lingue»».</td></tr>" +
			"<tr><td>Traduzione</td><td>L'interruttore nel titolo attiva la traduzione, «Lingua di traduzione» sceglie la lingua. Con la traduzione la finestra ha due parti: sopra, in un colore più tenue, ciò che è stato detto, sotto la traduzione; il bordo tra le due si trascina con il mouse, e «Righe di testo» vale allora per ciascuna parte. Il titolo della finestra dice «Traduzione» e le lingue, per esempio EN → RU. Il parlato viene tagliato in frasi man mano, e ogni frase va subito alla traduzione; il traduttore riceve insieme a lei le frasi precedenti, così una frase spezzata in pezzi si traduce in modo coerente. Una frase che non si è potuta tradurre è mostrata come è stata sentita. Se la traduzione è attiva ma niente può tradurre, una riga sotto il titolo «Traduzione» dice perché — è l'unico punto della scheda che segnala che la finestra mostra il testo senza traduzione. La traduzione viene salvata in un file a parte accanto alla trascrizione. Il traduttore si sceglie nel blocco «Traduttore» qui sotto, con uno dei tre riquadri; il programma non lo cambia mai da solo.</td></tr>" +
			"<tr><td>Tradurre frasi intere</td><td>Taglia il parlato per la traduzione non alle pause, ma alla fine delle frasi: un piccolo modello di punteggiatura sul processore capisce dal senso dove finisce la frase, e il traduttore la riceve intera, perciò la traduzione arriva un po' più tardi. Se una frase dura più di otto secondi, il traduttore «Alta qualità» e il server esterno mostrano prima una bozza della traduzione di ciò che è stato detto, e quando la frase finisce la sostituisce la traduzione della frase intera; solo questa va nella trascrizione. Serve il modello Horizon Punctuation Small, 289 MB. Finché manca, la riga dice «Ancora nessun modello per questo.» e ha un pulsante che scarica il modello e poi attiva da solo l'impostazione; durante lo scaricamento si vedono la percentuale e una croce che lo annulla. Il modello si elimina nella scheda «Modelli». Senza il modello, o se smette di rispondere, il parlato viene tagliato alle pause come prima.</td></tr>" +
			"<tr><td>Alta qualità</td><td>Un modello di traduzione sulla scheda grafica: traduce meglio di tutti, frase per frase, un attimo dopo il parlato. L'argomento della conversazione e i suoi termini il traduttore li ricava da solo, da ciò che è già stato detto, e mantiene gli stessi termini per tutta la conversazione. Sotto, il riquadro mostra i modelli di traduzione scaricati con gli stessi riquadri dei modelli della scheda «Lingue»: il nome, le barre di precisione e velocità, quanta memoria della scheda grafica serve e quanto spazio occupa su disco. Traduce quello con l'interruttore attivo; per cambiare modello, attivane un altro. Consigliamo Gemma 4 E4B: è più precisa con i termini. Un modello che non entra nella scheda grafica o che si sta ancora scaricando non si può scegliere: il suo riquadro dice perché o mostra la percentuale e una croce che annulla lo scaricamento. Il tuo file .gguf della cartella models compare anche lui nell'elenco, ma non è verificato e la traduzione potrebbe non riuscire. Gli altri modelli si scaricano e si eliminano nella scheda «Modelli»; ci porta la targhetta sotto l'elenco. Se non c'è ancora nessun modello, il riquadro propone di scaricare quello consigliato; se non entra nella tua scheda grafica, invece di proporlo dice perché. Il modello viene caricato sulla scheda grafica quando partono i sottotitoli e la lascia quando finiscono; se cambi modello durante i sottotitoli, viene caricato il nuovo e le frasi lo aspettano.</td></tr>" +
			"<tr><td>Veloce</td><td>Un motore di traduzione leggero sul processore: una frase richiede pochi centesimi di secondo e la traduzione è più letterale di quella del modello. Gli servono pacchetti di lingua da circa 35 MB ciascuno. La riga «pacchetti di lingua» mostra le coppie aggiunte, per esempio English → Русский; «Aggiungi pacchetto» apre l'elenco delle coppie verso la lingua di traduzione attuale con la dimensione ancora da scaricare, e un clic su una coppia avvia lo scaricamento. I pacchetti esistono solo da e verso l'inglese, quindi le altre coppie si traducono in due passaggi, attraverso l'inglese, e servono entrambi i pacchetti; un pacchetto in comune si scarica una volta. La croce accanto a una coppia annulla lo scaricamento o, al secondo clic, toglie la coppia insieme ai pacchetti che nessun'altra coppia usa. Quando la lingua del parlato è rilevata automaticamente, si riconosce dalle prime parole, e si traduce il parlato per cui c'è un pacchetto.</td></tr>" +
			"<tr><td>Server esterno</td><td>Lo stesso server della scheda «Post-elaborazione»: OpenAI, Groq, il tuo vLLM — qualsiasi cosa con API compatibile. Si configura e si prova in questo riquadro come là, e una modifica in un punto si vede nell'altro; configurarlo qui non lo attiva per la post-elaborazione. Ogni frase finita dei sottotitoli va a questo server; l'audio non esce mai. I pulsanti «Prova connessione», «Cancella» e «Configura» funzionano come nella scheda «Post-elaborazione».</td></tr>" +
			"<tr><td>Finestra dei sottotitoli</td><td>Dove sta, quanto è grande e quanto sono grandi le lettere. «Disposizione» mette le due parti della finestra con traduzione una sopra l'altra — «su due righe» — o affiancate, «su due colonne»: a sinistra ciò che si sente, a destra la traduzione; anche il confine tra le colonne si trascina con il mouse, e ogni colonna occupa tutta l'altezza della finestra, quindi ha il doppio delle righe. Senza traduzione le schede non cambiano nulla. La terza scheda, «solo traduzione», nasconde ciò che si sente: la finestra non si divide e mostra solo la traduzione, e la trascrizione si scrive come prima. «Dimensione del testo» si sceglie con una di tre tessere con lettere; accanto è scritta la dimensione scelta. La posizione si sceglie sull'immagine di uno schermo, come per la barra di dettatura: un clic su uno dei nove posti mette lì la finestra, e con «Posto tuo» può stare ovunque, trascinando il segno sull'immagine o la finestra stessa; con più monitor si può scegliere lo schermo. La dimensione si cambia con il mouse dai bordi e dagli angoli; l'altezza si ferma su righe intere, e larghezza e righe vengono ricordate per ogni risoluzione dello schermo. «Righe di testo» vale dove non c'è ancora una dimensione, e «Ripristina la dimensione» dimentica quelle impostate. La rotella del mouse sopra la finestra scorre il testo indietro di tre righe a scatto; mentre leggi il testo precedente, quello nuovo non lo sposta, e il segno «all'ultimo ↓» nel titolo riporta al parlato in corso. Nella scheda sono le righe: «Dimensione della finestra» per la dimensione e il suo ripristino, «Posto tuo» per un posto qualsiasi, «Dove mostrare la finestra» per il posto sull’immagine dello schermo, «Schermo» per il monitor.</td></tr>" +
			"<tr><td>Salva la trascrizione</td><td>Ogni sessione scrive un file di testo nella cartella transcripts accanto al programma: una prima riga con data, lingua e modello, poi ogni riga finita con l'ora in cui è cominciata. Finché la prima riga non è finita, non viene scritto nulla. Con la traduzione attiva, il nome della trascrizione porta original e il codice della lingua parlata, e accanto compare un secondo file con translation e il codice della lingua di destinazione, per esempio 2026-11-12_10-18-29_original_EN.txt e 2026-11-12_10-18-29_translation_RU.txt. La riga «Cartella delle trascrizioni» mostra dove si trovano, e il pulsante «Apri la cartella» apre quella cartella.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Le persone con cui parli devono sapere che le loro parole vengono trascritte.</div>" +
			"<p class=\"wh\" id=\"s-meet\">La scheda «Riassunti»</p>" +
			"<p>Una riunione è una conversazione che i sottotitoli hanno salvato in un file: una chiamata, una lezione o un video di più di un minuto. La scheda le mostra tutte, prima le più recenti, e la ricerca in testa all'elenco cerca non solo nei riassunti ma anche nelle conversazioni. Premi una tessera e la riunione si apre; la freccia a sinistra del nome, Esc o un clic su «Riassunti» nel menu riportano all'elenco.</p>" +
			"<p>Ogni riunione può avere un riassunto: di cosa si è discusso, cosa si è deciso e cosa c'è da fare. Le sue impostazioni stanno sotto l'elenco, nel blocco «Riassunto».</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Scrivi il riassunto</td><td>Il pulsante sulla tessera di una riunione e al suo interno. Se il modello non c'è ancora, l'app chiede se scaricarlo e scrive il riassunto quando il modello è pronto. Più riunioni si mettono in coda, e la croce accanto all'avanzamento ferma il lavoro.</td></tr>" +
			"<tr><td>Scrivere il riassunto subito dopo la riunione</td><td>Quando fermi i sottotitoli, il riassunto si scrive da solo se la conversazione è durata più di cinque minuti. Disattivato finché non lo attivi.</td></tr>" +
			"<tr><td>Lingua del riassunto</td><td>In che lingua scrivere, qualunque sia quella parlata. I riassunti già pronti non cambiano.</td></tr>" +
			"<tr><td>In breve · Deciso · Da fare · Domande aperte · Di cosa si è parlato</td><td>Le parti del riassunto; quelle vuote non compaiono. A sinistra di una voce c'è l'ora in cui se ne è parlato: premi la voce e la conversazione si apre in quel punto.</td></tr>" +
			"<tr><td>Conversazione</td><td>Tutto il testo della riunione con gli orari. Se i sottotitoli sono stati tradotti, un selettore mostra la traduzione o l'originale. La freccia accanto è «Apri il file della trascrizione».</td></tr>" +
			"<tr><td>Copia</td><td>Mette il riassunto come testo negli appunti, per incollarlo in una mail o in una chat.</td></tr>" +
			"<tr><td>Riscrivi</td><td>Scrive il riassunto un'altra volta e sostituisce il precedente.</td></tr>" +
			"<tr><td>Elimina la riunione</td><td>Sposta trascrizione, traduzione e riassunto nel Cestino di Windows. Una chiavetta USB o un'unità di rete non ha il Cestino: lì i file vengono eliminati per sempre, e la domanda lo dice.</td></tr>" +
			"</table>" +
			"<p>Un riassunto può sbagliare: il modello confonde chi ha proposto cosa e che cosa si è deciso alla fine. Per questo le voci portano un orario: controlla le cose importanti nella conversazione. L'app non sa chi parla: un compito ha un responsabile solo quando il nome è stato detto ad alta voce.</p>" +
			"<p>Il riassunto lo scrive il modello Gemma 4 E4B sulla tua scheda grafica e richiede 4 GB della sua memoria. Senza una scheda così le riunioni si aprono, si cercano e si eliminano lo stesso, solo senza riassunti. Se i sottotitoli li traduce il tuo server, è lui a scrivere il riassunto: la scheda grafica non serve, ma il testo della conversazione gli viene inviato. I sottotitoli vengono prima: finché hanno bisogno della scheda grafica il riassunto aspetta, e uno già iniziato cede il posto e poi viene scritto da capo.</p>" +
			"<p>Il riassunto finito è un file di testo nella cartella transcripts accanto alla trascrizione, con la parola summary nel nome.</p>" +
			"<p class=\"wh\" id=\"s-stats\">La scheda «Statistiche»</p>" +
			"<p>Quanto hai dettato e quanto tempo ti ha fatto risparmiare. Il programma conserva solo numeri per giorno: dettature, parole, secondi di parlato, lingue, programmi, modelli e tempo dei sottotitoli; il testo delle dettature qui non c'è. Le statistiche vengono tenute sempre, anche con la cronologia spenta. Le parole dettate nei programmi dell'elenco «Non registrare mai da questi programmi» della scheda «Cronologia» vengono contate, ma finiscono in «Altri» e non sotto il nome del programma.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Totali</td><td>Il periodo si sceglie con i pulsanti «Settimana», «Mese», «Trimestre», «Semestre» e «Anno» — gli ultimi 7, 30, 90, 180 e 365 giorni fino a oggi —, «Da sempre» e «Personalizzato»; accanto sono scritte le sue date. Un periodo personalizzato aggiunge i campi «dal» e «al»: un clic apre un calendario, si può scegliere qualsiasi giorno dal primo giorno delle statistiche a oggi e, se l'inizio cade dopo la fine, il programma li scambia. La scelta è comune con il riquadro di «Stato» e viene ricordata. Tre numeri: quante dettature, quante parole contenevano e quanti minuti hai parlato. «Risparmiato» è il tempo che servirebbe a digitare quelle parole meno il tempo in cui hai parlato, in minuti interi; la riga accanto mostra le due parti.</td></tr>" +
			"<tr><td>Se digiti</td><td>La tua velocità di digitazione, da 10 a 150 parole al minuto, 40 di default. Cambia solo «Risparmiato» in questa scheda e in «Stato». Se digitare non richiede più tempo che parlare, il risparmio è 0 e la riga lo dice.</td></tr>" +
			"<tr><td>Per giorno</td><td>Barre di parole del periodo: fino a 31 giorni, per giorno; fino a sei mesi, per settimana dal lunedì alla domenica; oltre e da sempre, per mese; il titolo del blocco dice cosa mostrano. Il giorno, la settimana o il mese in corso è evidenziato. Punta una barra per vederne le date e il numero.</td></tr>" +
			"<tr><td>Lingue</td><td>In quali lingue hai dettato: la quota di parole e quante. Quando la lingua è rilevata automaticamente, il programma la riconosce dalle parole della dettatura stessa e, se non ci riesce, scrive «Auto».</td></tr>" +
			"<tr><td>Programmi</td><td>Dove è andato il testo: i cinque programmi con la quota di parole più alta, con il nome che il programma stesso si dà, ad esempio Google Chrome, e il resto in una riga «Altri».</td></tr>" +
			"<tr><td>Velocità</td><td>Quanto passa in media dal rilascio dei tasti all'inserimento del testo, per ogni modello di riconoscimento separatamente, e quante dettature ha riconosciuto.</td></tr>" +
			"<tr><td>Sottotitoli</td><td>Per quanto tempo i sottotitoli hanno ascoltato l'audio e quanto ne hanno tradotto, e sotto la traduzione per coppia di lingue. Il blocco compare se nel periodo ci sono stati sottotitoli.</td></tr>" +
			"<tr><td>Azzera le statistiche</td><td>Cancella tutti i numeri di tutti i giorni. Prima il programma chiede conferma.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\">Prima della prima dettatura la scheda mostra cosa comparirà qui e la scorciatoia con cui dettare.</p>" +
			"<p class=\"wh\" id=\"s-about\">«Informazioni» e «Contatti»</p>" +
			"<p>Nella scheda «Informazioni» c'è un breve testo su che cos'è l'app e su come è fatta, e l'elenco di tutte le librerie di terzi con cui è costruita, con le loro licenze. I nomi sono cliccabili e portano alle pagine di quei progetti. C'è anche un link al repository, dove si trovano il codice sorgente e tutte le versioni.</p>" +
			"<p>«Contatti» ha tre riquadri: l'e-mail, il repository e una pagina per bug e idee. Ognuno dice a che cosa serve e riporta l'indirizzo, che puoi selezionare e copiare. In basso c'è un solo pulsante: «Scrivi» apre il tuo programma di posta con il destinatario già compilato, «Apri» apre il repository nel browser, «Segnala» la pagina di bug e idee. L'icona accanto all'indirizzo e-mail lo copia.</p>" +
			"<p class=\"wh\" id=\"s-files\">Che cosa c'è nella cartella dell'app</p>" +
			"<p>L'app è portabile: tutte le sue cose stanno in una sola cartella e non si spargono da nessun'altra parte.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>config.json</td><td>Tutte le tue impostazioni in un unico file di testo. Puoi copiarlo su un altro computer per non dover configurare tutto da capo.</td></tr>" +
			"<tr><td>holdtotype.log</td><td>Il registro. Il primo posto da guardare se l'app si comporta in modo strano.</td></tr>" +
			"<tr><td>holdtotype-history.json</td><td>La cronologia delle dettature, se l'hai attivata. Testo normale: se vuoi, puoi anche solo eliminare il file.</td></tr>" +
			"<tr><td>holdtotype-stats.json</td><td>Statistiche: numeri per giorno, senza testo; elimina il file per ricominciare da zero.</td></tr>" +
			"<tr><td>models</td><td>La cartella dei modelli scaricati, la parte più pesante con diversi gigabyte: modelli di riconoscimento, modelli editor, il modello di traduzione dei sottotitoli e, in models/fast, i pacchetti linguistici del traduttore «Veloce». Anche questa si può portare su un altro computer per non riscaricare nulla.</td></tr>" +
			"<tr><td>transcripts</td><td>Le trascrizioni dei sottotitoli, un file di testo per sessione, le loro traduzioni quando la traduzione è attiva, e i riassunti delle riunioni, con la parola summary nel nome. Sono documenti tuoi: il programma di disinstallazione li elimina solo se gli chiedi di cancellare anche impostazioni e dati.</td></tr>" +
			"<tr><td>whisper-server, sherpa-server, llama-server, fast-translator</td><td>I piccoli programmi che fanno girare i modelli: whisper-server e sherpa-server con sherpa-online-server per il riconoscimento, llama-server per il modello editor, llama-server-gpu per il modello di traduzione sulla scheda grafica, fast-translator per il traduttore «Veloce». Senza di loro un modello è solo un file che nessuno sa leggere.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-privacy\">Che cosa va su internet e che cosa no</p>" +
			"<ul>" +
			"<li><b>La voce</b> non viene salvata né inviata, a meno che tu stesso non abbia attivato il riconoscimento su un altro computer.</li>" +
			"<li><b>I sottotitoli</b> vengono riconosciuti qui, come la dettatura, e la trascrizione resta nella cartella transcripts; con il riconoscimento su un altro computer, le frasi vanno a quel server; con la traduzione tramite il server esterno, anche ogni frase finita va lì.</li>" +
			"<li><b>Il testo</b> non lascia il computer, a meno che tu stesso non abbia attivato un server esterno di post-elaborazione.</li>" +
			"<li><b>La cronologia</b> è un file accanto all'app e si cancella secondo la durata che imposti tu.</li>" +
			"<li><b>La rete</b> serve per scaricare un modello, il modello di traduzione o un pacchetto linguistico, per cercare modelli su Hugging Face e per cercare aggiornamenti. Il controllo si può disattivare.</li>" +
			"<li><b>La chiave</b> di un servizio esterno è salvata cifrata con gli strumenti di Windows e non finisce mai nel registro.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-trouble\">Se qualcosa va storto</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Il testo non compare nel campo</td><td>Il programma non accetta di incollare dagli appunti. Attiva «Digitazione carattere per carattere» nella scheda «Controlli e comportamento» oppure aggiungi un breve ritardo prima di inserire.</td></tr>" +
			"<tr><td>La dettatura non parte</td><td>La scorciatoia da tastiera è occupata da un altro programma. Impostane un'altra, meglio con il tasto Windows: quelle vengono occupate più di rado.</td></tr>" +
			"<tr><td>È stato registrato solo silenzio</td><td>Il microfono è sbagliato o disattivato. Apri la scheda «Microfono», guarda l'indicatore di livello e premi «Controlla il microfono».</td></tr>" +
			"<tr><td>La prima dettatura è arrivata più tardi del solito</td><td>Il modello viene caricato in memoria al primo uso dopo l’avvio, e di nuovo dopo essere stato scaricato: con il pulsante «Libera», con l’icona nella riga del modello o con l’impostazione «Scaricare i modelli quando inattivi». La registrazione parte comunque subito, e il testo compare appena il modello è caricato. Se l’attesa ti disturba, imposta «Scaricare i modelli quando inattivi» nella scheda «Modelli» su «non scaricare».</td></tr>" +
			"<tr><td>Il modello non è installato</td><td>«Stato» e la riga in fondo alla finestra dicono per quale lingua manca il modello. Scaricalo nella scheda «Modelli» o scegli un altro modello installato per quella lingua nella scheda «Lingue».</td></tr>" +
			"<tr><td>I sottotitoli non vengono tradotti</td><td>Sotto il titolo «Traduzione» della scheda «Sottotitoli e traduzione» una riga dice perché: il modello di traduzione o un pacchetto linguistico non è scaricato o si sta ancora scaricando, il server esterno non è configurato, oppure la lingua di traduzione è la stessa del parlato. Scarica ciò che manca, configura il server o scegli un altro traduttore; il programma non cambia mai traduttore da solo. Ricorda che «Server esterno» invia ogni frase riconosciuta al suo indirizzo.</td></tr>" +
			"<tr><td>Compare «Riconoscimento non disponibile»</td><td>È scelto il riconoscimento su un altro computer, ma l'indirizzo non è impostato. Scrivi l'indirizzo o torna a «Su questo computer».</td></tr>" +
			"<tr><td>La post-elaborazione non cambia nulla</td><td>Non è spuntato nessun prompt, non è scelto un modello oppure il server esterno non risponde. Il motivo è scritto nella scheda stessa, accanto all'interruttore.</td></tr>" +
			"<tr><td>Il testo è strano, alcune parole sono cambiate</td><td>Dai un'occhiata a «Regole»: molto probabilmente è scattata una sostituzione o un comando vocale.</td></tr>" +
			"<tr><td>Nessuno dei casi precedenti</td><td>«Sistema» → «Apri il registro». L'app ci scrive tutto di sé, e il motivo di solito è spiegato a parole.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\" style=\"margin-top:16px\">Non hai trovato la risposta? Scrivi un'e-mail dalla scheda «Contatti» o segnala il problema nel repository. L'autore legge entrambe.</p>",
		"S_WIZ_HELLO":      "Due minuti di configurazione",
		"S_WIZ_HELLO_TEXT": "{app} trasforma la voce in testo proprio dove si trova il cursore: tieni premuta la combinazione, pronuncia una frase, rilascia — il testo è lì. Tutto gira sul tuo computer, l'audio non esce mai.",
		"S_WIZ_LATER":      "Tutto quello che scegliamo ora si può cambiare dopo nelle impostazioni.",
		"S_WIZ_MODEL_TEXT": "Il modello per la tua lingua viene scelto per te e si scarica in background.",
		"S_WIZ_PICKED":     "Scelto per: %s",
		"S_WIZ_DL_BG":      "Si scarica in background, puoi andare avanti",
		"S_WIZ_DL_FAIL":    "Il download si è interrotto: %s",
		"S_WIZ_RETRY":      "Riprova",
		"S_WIZ_TRY_DL":     "Il modello si sta ancora scaricando (%d%%). Il campo funzionerà appena sarà pronto.",
		"S_WIZ_TRY_LOAD":   "Caricamento del modello…",
		"S_WIZ_TRY_LIVE":   "Con %s le parole compaiono sulla barra mentre stai ancora parlando.",
		"S_WIZ_DONE_DL":    "Il modello si sta ancora scaricando. La dettatura inizierà a funzionare da sola appena sarà pronto.",
		"S_WIZ_INPUT_TEXT": "Questa è la combinazione da tenere premuta mentre parli. Di' qualcosa e controlla che la barra del livello si muova.",
		"S_WIZ_T_TRY":      "Prova",
		"S_WIZ_TRY_PH":     "il testo apparirà qui",
		"S_WIZ_T_DONE":     "Fatto",
		"S_WIZ_DONE_TEXT":  "{app} vive nell'area di notifica: clic sinistro sull'icona per le impostazioni, destro per il menu. Puoi dettare in qualsiasi finestra con un cursore di testo.",
		"S_AUTORUN":        "Avvia con Windows",
		"S_AUTORUN_SUB":    "Una voce nell'avvio automatico dell'utente corrente",
		"S_WIZ_SKIP":       "Salta",
		"S_WIZ_BACK":       "Indietro",
		"S_WIZ_NEXT":       "Avanti",
		"S_WIZ_FINISH":     "Fine",
		"S_WIZ_WAIT":       "Aspetto la prima frase…",
		"S_WIZ_HEARD":      "Sentito:",
		"S_WIZ_HAVE":       "Tutto il necessario è già scaricato",
		"S_WIZ_TRY_TEXT":   "Metti il cursore nel campo qui sotto, tieni premuto %s, di' una frase e rilascia.",
	}
	settingsStrings["pl"] = map[string]string{
		"S_SUBS_ON": "Napisy działają",
		"S_SUBS_HERO_HINT": "włącz je — rozmowa albo film zamienią się w tekst na ekranie",
		"S_SUBS_HERO_START": "Włącz ręcznie",
		"S_SUBS_HERO_STOP": "Wyłącz",
		"S_UPDATED_TO": "Zaktualizowano do wersji %s",
		"S_SUBS_HERO_LIVE": "%s · słowa w trakcie mówienia",
		"S_SUBS_HERO_PHRASES": "%s · tekst po każdym zdaniu",
		"S_NAV_SUBS": "Napisy i tłumaczenie",
		"S_SUBS_HINT": "Aplikacja zapisuje to, co odtwarza komputer — rozmowę, film — i pokazuje słowa w oknie nad innymi.",
		"S_SUBS_NOTICE": "Twoi rozmówcy powinni wiedzieć, że ich słowa są zapisywane.",
		"S_SUBS_START": "Włącz napisy",
		"S_SUBS_STOP": "Wyłącz napisy",
		"S_SUBS_OFF": "Napisy są wyłączone",
		"S_SUBS_LOADING": "Wczytuję %s…",
		"S_SUBS_LISTEN_LIVE": "Słucham dźwięku komputera · %s, słowa w trakcie mówienia",
		"S_SUBS_LISTEN_PHRASES": "Słucham dźwięku komputera · %s, tekst po każdym zdaniu",
		"S_SUBS_RESTARTING": "Rozpoznawanie uruchamia się ponownie…",
		"S_SUBS_LANG": "Język mowy",
		"S_SUBS_LANG_SUB": "Język tego, czego słuchasz, osobno od języka dyktowania",
		"S_SUBS_M_LIVE": "Pisać będzie %s: słowa pojawiają się w trakcie mówienia.",
		"S_SUBS_M_PHRASES": "Pisać będzie %s: tekst pojawia się po zakończeniu każdego zdania.",
		"S_SUBS_M_ABSENT": "Dla tego języka wybrano %s, ale nie jest zainstalowany.",
		"S_SUBS_M_WHISPER": "%s to model Whisper: na procesorze potrzebuje wielu sekund na każde zdanie, więc tekst będzie mocno spóźniony względem mowy. Do napisów lepiej nadaje się model strumieniowy albo szybki.",
		"S_SUBS_GO_MODELS": "Otwórz „Języki”",
		"S_SUBS_REMOTE": "Rozpoznawanie działa na innym komputerze: każde zdanie jest wysyłane na ten serwer.",
		"S_SUBS_TR": "Tłumaczenie",
		"S_SUBS_TR_ONLY_SUB": "to, co słychać, jest ukryte, okno nie dzieli się na części",
		"S_SUBS_FPK_ABSENT": "Nie pobrany",
		"S_SUBS_TR_LANG": "Język tłumaczenia",
		"S_SUBS_SENT": "Tłumacz całe zdania",
		"S_SUBS_SENT_SUB": "model rozpoznaje po sensie, gdzie kończy się zdanie, i tłumaczy się je w całości; tłumaczenie przychodzi trochę później",
		"S_SUBS_SENT_NONE": "Nie ma jeszcze modelu do tego.",
		"S_PUNCT_FOR": "do napisów: znajduje koniec zdania",
		"S_PUNCT_USED": "używany do napisów: znajduje koniec zdania",
		"S_PUNCT_TIP": "model interpunkcji na procesorze: rozpoznaje po sensie, gdzie kończy się zdanie, w 89 językach",
		"S_PUNCT_DEL_USED": "Model „%s” jest teraz %s. Usunąć go? Napisy znów będą tłumaczone według pauz w mowie.",
		"S_SUBS_TR_MISS_MODEL_GET": "Wybrano „Dokładny”, ale model tłumaczenia jeszcze się pobiera, więc na razie tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_TR_MISS_PACK_GET": "Wybrano „Szybki”, ale pakiet językowy %s jeszcze się pobiera, więc na razie tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_TR_MISS_PACKS": "Wybrano „Szybki”, ale dla tego języka tłumaczenia nie ma żadnego pakietu językowego, więc tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_TR_MISS_PACKS_GET": "Wybrano „Szybki”, ale pakiet językowy jeszcze się pobiera, więc na razie tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_Q_HINT": "model na karcie graficznej: tłumaczenie przychodzi fraza po frazie, chwilę po mowie",
		"S_SUBS_F_HINT": "lekki silnik, działa bez karty graficznej: tłumaczy frazę w kilka setnych sekundy, dosłowniej niż model",
		"S_SUBS_F_USED": "zajęte",
		"S_SUBS_F_NONE": "brak",
		"S_SUBS_F_GETTING": "pobieranie… %s%",
		"S_SUBS_F_AUTO": "Język mowy jest rozpoznawany po pierwszych słowach; tłumaczona jest mowa, dla której jest pakiet.",
		"S_SUBS_F_TWO": "%s jest tłumaczone w dwóch krokach: najpierw na angielski, potem na %s.",
		"S_SUBS_F_TO_DE": "niemiecki",
		"S_SUBS_F_TO_ES": "hiszpański",
		"S_SUBS_F_TO_FR": "francuski",
		"S_SUBS_F_TO_IT": "włoski",
		"S_SUBS_F_TO_PL": "polski",
		"S_SUBS_F_TO_UK": "ukraiński",
		"S_SUBS_F_TO_RU": "rosyjski",
		"S_SUBS_F_ADD": "Dodaj pakiet",
		"S_SUBS_ADD_TITLE": "Dodaj pakiet językowy",
		"S_SUBS_ADD_HAVE": "już pobrany",
		"S_SUBS_ADD_HINT": "Lekki silnik ma pakiety tylko z angielskim. Pozostałe pary są tłumaczone w dwóch krokach — najpierw na angielski, potem z niego — i potrzebują obu pakietów.",
		"S_SUBS_PACK_DLG": "Pobieranie pakietu językowego",
		"S_SUBS_PACK_ASK": "Pakiet językowy „%s” nie jest pobrany (%s). Zacząć pobieranie?",
		"S_SUBS_API_HINT": "Napisy tłumaczy serwer zewnętrzny: OpenAI, Groq, własny vLLM — cokolwiek ze zgodnym API. To ten sam serwer co dla obróbki końcowej: jeśli zmienisz go tutaj, zmieni się i tam.",
		"S_SUBS_API_NONE": "nieskonfigurowany",
		"S_SUBS_API_WARN": "⚠ Rozpoznany tekst napisów będzie trafiał pod ten adres. Dźwięk nigdy nie wychodzi. Klucz jest przechowywany zaszyfrowany.",
		"S_SUBS_API_CLEAR_MORE": "Napisy zostaną bez tłumaczenia, dopóki nie wybierzesz innego tłumacza.",
		"S_SUBS_ROWS_SUB": "przy włączonym tłumaczeniu — w każdej części okna",
		"S_SUBS_ROWS_SUB_COLS": "przy tłumaczeniu w dwóch kolumnach — dwa razy więcej: wiersze są tam o połowę krótsze",
		"S_SUBS_LAYOUT": "Układ",
		"S_SUBS_LAYOUT_ROWS": "w dwóch wierszach",
		"S_SUBS_LAYOUT_COLS": "w dwóch kolumnach",
		"S_SUBS_LAYOUT_ONLY": "tylko tłumaczenie",
		"S_SUBS_ROWS_SUB_ONLY": "okno się nie dzieli: tyle wierszy w całym oknie",
		"S_SUBS_LAYOUT_TIP": "granicę między częściami można przeciągać myszą",
		"S_SUBS_TR_SAME": "Język tłumaczenia jest taki sam jak język mowy: nie ma czego tłumaczyć.",
		"S_SUBS_WHO_QUALITY": "Dokładny",
		"S_SUBS_WHO_TITLE": "Tłumacz",
		"S_LISTEN_TITLE": "Czego słuchać",
		"S_LISTEN_LEAD": "Napisy słuchają całego dźwięku komputera albo tylko wybranych programów — na przykład samej rozmowy, bez muzyki i powiadomień.",
		"S_LISTEN_ALL": "Cały dźwięk komputera",
		"S_LISTEN_ALL_HINT": "wszystko, co odtwarza komputer: rozmowy, filmy, muzyka, powiadomienia",
		"S_LISTEN_APPS": "Wybrane programy",
		"S_LISTEN_APPS_HINT": "tylko to, co odtwarzają programy włączone poniżej",
		"S_LISTEN_HEAD": "Programy z dźwiękiem",
		"S_LISTEN_REFRESH": "Odśwież",
		"S_LISTEN_PLAY": "odtwarza dźwięk",
		"S_LISTEN_QUIET": "milczy",
		"S_LISTEN_GONE": "nieuruchomiony",
		"S_LISTEN_WHOLE": "Wybiera się cały program: kart przeglądarki nie da się rozdzielić.",
		"S_LISTEN_EMPTY": "Teraz żaden program nie odtwarza dźwięku. Włącz dźwięk w potrzebnym programie i naciśnij „Odśwież”.",
		"S_LISTEN_WAIT": "Napisy zaczną słuchać, gdy tylko któryś z wybranych programów odtworzy dźwięk.",
		"S_LISTEN_NONE": "Włącz przynajmniej jeden program — inaczej napisy nie mają czego słuchać.",
		"S_LISTEN_CANT": "Windows na tym komputerze nie udostępnia dźwięku pojedynczego programu. Napisy słuchają całego dźwięku.",
		"S_LISTEN_MIC": "Słyszeć też mój mikrofon",
		"S_LISTEN_MIC_SUB": "twój głos też trafi do napisów i tłumaczenia; potrzebne są słuchawki, inaczej mikrofon usłyszy rozmówców drugi raz",
		"S_LISTEN_ON": "słuchają %s",
		"S_LISTEN_ON_ALL": "słuchają całego dźwięku komputera i mikrofonu",
		"S_LISTEN_OFF": "włącz je — mowa z %s zamieni się w tekst na ekranie",
		"S_LISTEN_OFF_ALL": "włącz je — dźwięk komputera i mikrofon zamienią się w tekst na ekranie",
		"S_LISTEN_OFF_NONE": "włącz programy na karcie „%s” — napisy będą słuchać tylko ich",
		"S_LISTEN_WAIT1": "czekają na %s: program jeszcze nie odtwarza dźwięku",
		"S_LISTEN_WAITN": "czekają na %s: żaden jeszcze nie odtwarza dźwięku",
		"S_LISTEN_WAIT0": "czekają: włącz przynajmniej jeden program na karcie „%s”",
		"S_LISTEN_STATE1": "Napisy czekają na %s: program jeszcze nie odtwarza dźwięku",
		"S_LISTEN_STATEN": "Napisy czekają na %s: żaden jeszcze nie odtwarza dźwięku",
		"S_LISTEN_STATE0": "Napisy czekają: włącz przynajmniej jeden program poniżej",
		"S_LISTEN_AND": " i ",
		"S_LISTEN_SEP": ", ",
		"S_LISTEN_MORE_ON": "one:jeszcze %d programu|few:jeszcze %d programów|many:jeszcze %d programów|other:jeszcze %d programu",
		"S_LISTEN_MORE_OFF": "one:jeszcze %d programu|few:jeszcze %d programów|many:jeszcze %d programów|other:jeszcze %d programu",
		"S_LISTEN_MORE_WAIT": "one:jeszcze %d program|few:jeszcze %d programy|many:jeszcze %d programów|other:jeszcze %d programu",
		"S_LISTEN_MIC_ON": "mikrofonu",
		"S_LISTEN_MIC_OFF": "mikrofonu",
		"S_LISTEN_MICQ1": "słuchają mikrofonu; %s jeszcze nie odtwarza dźwięku",
		"S_LISTEN_MICQN": "słuchają mikrofonu; wybrane programy jeszcze nie odtwarzają dźwięku",
		"S_LISTEN_MICQ0": "słuchają mikrofonu; nie wybrano programów",
		"S_SUBS_WHO_SERVER": "Serwer zewnętrzny",
		"S_SUBS_TRM_CHECKING": "Sprawdzanie pliku…",
		"S_SUBS_TRM_READY": "Gotowy",
		"S_SUBS_TRM_RUNNING": "Gotowy, załadowany na kartę graficzną",
		"S_SUBS_TRM_BAD": "Plik w folderze models jest uszkodzony lub niepełny",
		"S_SUBS_TRM_ERR": "Nie pobrany: %s",
		"S_SUBS_TRM_SMALL": "Ten komputer go nie uruchomi: potrzebna karta graficzna z co najmniej %s GB własnej pamięci, Twoja ma %s GB.",
		"S_SUBS_TRM_INTEGRATED": "Ten komputer go nie uruchomi: ma tylko zintegrowaną grafikę, która dzieli pamięć z komputerem.",
		"S_SUBS_TRM_NOCARD": "Ten komputer go nie uruchomi: Windows nie zgłasza żadnej karty graficznej.",
		"S_SUBS_TRM_UNKNOWN": "Ten komputer go nie uruchomi: ta wersja Windows nie opisuje swojej karty graficznej.",
		"S_SUBS_TRM_DOWN": "Nie uruchomił się: %s",
		"S_SUBS_TRM_DEL_SURE": "Usunąć?",
		"S_SUBS_TRM_W_VULKAN": "sterownik grafiki nie obsługuje Vulkan",
		"S_SUBS_TRM_W_DEVICE": "silnik nie widzi tej karty graficznej",
		"S_SUBS_TRM_W_MEMORY": "na karcie graficznej brakuje wolnej pamięci",
		"S_SUBS_TRM_W_CRASH": "silnik zatrzymał się podczas ładowania",
		"S_SUBS_TRM_W_TIMEOUT": "silnik nie odpowiedział na czas",
		"S_SUBS_TRM_W_PORT": "jego port zajmuje inny program",
		"S_SUBS_TRM_W_EXE": "obok programu brakuje llama-server-gpu.exe",
		"S_NAV_MEET": "Podsumowania",
		"S_MEET_HINT": "rozmów dłuższych niż minuta, które napisy zapisały do pliku",
		"S_MEET_FIND": "Szukaj podsumowania…",
		"S_MEET_EMPTY": "Tu pojawią się rozmowy, które napisy zapiszą do pliku.",
		"S_MEET_SUM": "Podsumowanie",
		"S_MEET_AUTO": "Pisz podsumowanie zaraz po spotkaniu",
		"S_MEET_AUTO_SUB": "gdy zatrzymasz napisy, jeśli rozmowa trwała dłużej niż pięć minut",
		"S_MEET_LANG": "Język podsumowania",
		"S_MEET_WHO": "Podsumowanie pisze %s, ten sam model, który tłumaczy napisy. Rozmowa zostaje na tym komputerze.",
		"S_MEET_WHO_ONLY": "Podsumowanie pisze %s. Rozmowa zostaje na tym komputerze.",
		"S_MEET_WHO_SERVER": "Podsumowanie pisze twój serwer, ten sam, który tłumaczy napisy. Tekst rozmowy jest do niego wysyłany.",
		"S_MEET_NEED": "Do podsumowania potrzebny jest model %s, %s.",
		"S_MEET_GETTING": "Pobieranie %s · %s",
		"S_MEET_NOCARD": "Do podsumowania potrzebna jest karta graficzna z 4 GB pamięci, a ten komputer takiej nie ma.",
		"S_MEET_NOSAVE": "Transkrypcja nie jest zapisywana, nowe spotkania się tu nie pojawią.",
		"S_MEET_SAVE_ON": "Włącz zapisywanie",
		"S_MEET_MAKE": "Napisz podsumowanie",
		"S_MEET_RETRY": "Spróbuj ponownie",
		"S_MEET_REDO": "Napisz od nowa",
		"S_MEET_DEL": "Usuń spotkanie",
		"S_MEET_BACK": "Wszystkie podsumowania",
		"S_MEET_STOP": "Zatrzymaj",
		"S_MEET_FILE": "Otwórz plik transkrypcji",
		"S_MEET_PLACE": "Pokaż to miejsce rozmowy",
		"S_MEET_ST_QUEUE": "czeka na swoją kolej…",
		"S_MEET_ST_SUBS": "czeka na koniec napisów…",
		"S_MEET_ST_MODEL": "czeka na model…",
		"S_MEET_ST_LOAD": "ładuje model…",
		"S_MEET_ST_READ": "czyta rozmowę…",
		"S_MEET_ST_WRITE": "pisze podsumowanie…",
		"S_MEET_ST_READ_N": "czyta rozmowę, część %s z %s…",
		"S_MEET_ST_WRITE_N": "pisze podsumowanie, część %s z %s…",
		"S_MEET_BRIEF": "W skrócie",
		"S_MEET_DECIDED": "Ustalono",
		"S_MEET_TODO": "Do zrobienia",
		"S_MEET_OPEN": "Otwarte pytania",
		"S_MEET_TOPICS": "O czym rozmawiano",
		"S_MEET_N_DECIDED": "ustalono %s",
		"S_MEET_N_TODO": "do zrobienia %s",
		"S_MEET_N_OPEN": "pytania %s",
		"S_MEET_TALK": "Rozmowa",
		"S_MEET_TR": "tłumaczenie",
		"S_MEET_ORIG": "oryginał",
		"S_MEET_NONE": "Nie ma jeszcze podsumowania",
		"S_MEET_DEL_ASK": "Usunąć spotkanie „%s”? Transkrypcja i wszystko, co do niej należy, trafią do Kosza systemu Windows.",
		"S_MEET_DEL_GONE": "Usunąć spotkanie „%s”? Transkrypcja i wszystko, co do niej należy, zostaną usunięte na zawsze: ten dysk nie ma Kosza.",
		"S_MEET_DEL_TITLE": "Usuwanie spotkania",
		"S_MEET_BUSY": "Tego spotkania nie można teraz usunąć: jego podsumowanie jest jeszcze pisane.",
		"S_MEET_ERR": "Podsumowanie się nie udało: %s.",
		"S_MEET_W_EMPTY": "model zwrócił pustą odpowiedź",
		"S_MEET_W_FILE": "plik się nie zapisał",
		"S_MEET_W_WINDOW": "okno modelu na twoim serwerze jest za małe na tę rozmowę",
		"S_MEET_W_NOSERVER": "serwer nie odpowiedział",
		"S_MEET_W_SERVER": "serwer odpowiedział błędem (%s)",
		"S_SUBS_TRM_DL": "Pobierz",
		"S_SUBS_TRM_CANCEL": "Anuluj",
		"S_SUBS_TRM_DEL": "Usuń",
		"S_SUBS_TRM_TERMS": "Warunki korzystania z modelu",
		"S_SUBS_Q_AUTO": "Temat rozmowy i jej terminy tłumacz ustala sam — na podstawie tego, co już padło.",
		"S_TRM_F_G4": "dokładniejszy w terminach",
		"S_TRM_F_G3": "dotychczasowy model",
		"S_TRM_F_TG": "najgładszy tekst; nie uwzględnia tematu rozmowy",
		"S_TRM_F_EU": "języki europejskie; potrzebna karta graficzna od 8 GB",
		"S_TRM_OWN_TIP": "plik %s z folderu models",
		"S_TRM_OWN_WARN": "niesprawdzony: tłumaczenie może się nie udać",
		"S_TRM_NOFIT": "nie mieści się: potrzebna karta graficzna od %s GB, Twoja ma %s GB",
		"S_TRM_VRAM": "pamięć karty graficznej: %s GB",
		"S_TRM_NOTOPIC": "nie uwzględnia tematu rozmowy",
		"S_TRM_DISK": "%s na dysku",
		"S_TRM_NONE": "Nie ma jeszcze modelu tłumaczenia.",
		"S_TRM_GET": "Pobierz %s · %s",
		"S_TRM_LIB_TIP": "model tłumaczenia na karcie graficznej: %s",
		"S_TRM_LIB_FOR": "do tłumaczenia napisów: %s",
		"S_TRM_REC": "polecany",
		"S_TRM_FITS": "mieści się w karcie graficznej",
		"S_SUBS_TR_MISS_CARD": "Wybrano „Dokładny”, ale karta graficzna tego komputera się nie nadaje, więc tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_TR_MISS_MODEL": "Wybrano „Dokładny”, ale model tłumaczenia nie jest pobrany, więc tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_TR_MISS_START": "Wybrano „Dokładny”, ale model tłumaczenia nie uruchomił się na karcie graficznej, więc do następnego uruchomienia napisów tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_TR_MISS_SERVER": "Wybrano „Serwer zewnętrzny”, ale nie jest skonfigurowany, więc tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_WHO_FAST": "Szybki",
		"S_SUBS_FPK": "pakiety językowe",
		"S_SUBS_FPK_CHECKING": "Sprawdzanie plików…",
		"S_SUBS_FPK_BAD": "Plik pakietu jest uszkodzony lub niepełny",
		"S_SUBS_FPK_ERR": "Nie pobrany: %s",
		"S_SUBS_FPK_EXE": "obok programu brakuje fast-translator.exe",
		"S_SUBS_TR_MISS_PACK": "Wybrano „Szybki”, ale pakiet językowy %s nie jest pobrany, więc tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_TR_MISS_LANG": "Wybrano „Szybki”, ale języka mowy nie udało się rozpoznać po słowach, więc do następnego uruchomienia napisów tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_TR_MISS_FAST": "Wybrano „Szybki”, ale lekki silnik tłumaczenia nie uruchomił się, więc do następnego uruchomienia napisów tekst jest pokazywany tak, jak go usłyszano.",
		"S_SUBS_KEY": "Skrót klawiszowy",
		"S_SUBS_KEY_SUB": "Włącza i wyłącza napisy z każdego okna",
		"S_SUBS_SAVE": "Zapisuj transkrypcję",
		"S_SUBS_SAVE_SUB": "Jeden plik tekstowy na każde uruchomienie w folderze transcripts obok programu, a przy włączonym tłumaczeniu drugi, z tłumaczeniem",
		"S_SUBS_FOLDER": "Folder transkrypcji",
		"S_SUBS_WINDOW": "Okno napisów",
		"S_SUBS_ROWS": "Wiersze tekstu",
		"S_SUBS_SIZE": "Rozmiar tekstu",
		"S_SUBS_SIZE_S": "Mały",
		"S_SUBS_SIZE_M": "Średni",
		"S_SUBS_SIZE_L": "Duży",
		"S_SUBS_BOX": "Rozmiar okna",
		"S_SUBS_BOX_SUB": "przeciągnij krawędzie i rogi okna myszą; rozmiar jest zapamiętywany dla każdej rozdzielczości ekranu, a „Wiersze tekstu” obowiązują, dopóki go nie ma",
		"S_SUBS_BOX_BTN": "Przywróć rozmiar",
		"S_SUBS_BOX_DONE": "Okno wróci do domyślnego rozmiaru",
		"S_SUBS_FREE": "Własne miejsce",
		"S_SUBS_FREE_SUB": "okno można przeciągnąć gdziekolwiek, miejsce jest zapamiętywane dla każdej rozdzielczości ekranu",
		"S_SUBS_POS": "Gdzie pokazywać okno",
		"S_SUBS_POS_SCHEME_SUB": "kliknij ekran — okno stanie w tym miejscu",
		"S_SUBS_POS_DRAG_SUB": "przeciągnij znacznik albo samo okno — stanie gdziekolwiek",
		"S_SUBS_MON": "Ekran",
		"S_SUBS_MON_SUB": "na którym monitorze pokazywać okno napisów",
		"S_TITLE": "{app} — Ustawienia", "S_DICT_HINT": "Terminy, nazwy i skróty oddzielone przecinkami — podpowiedź dla słuchu, nie polecenia. Działa dla Whispera; rosyjska mowa przez GigaAM tego nie używa. Zestaw domyślny podąża za językiem rozpoznawania, dopóki nie wpiszesz własnego.",
		"S_TR_DEFAULT": "Zmień język wyjściowego tekstu", "S_TR_TARGET": "Domyślny język wyjściowego tekstu", "S_TR_ASK": "Pytaj o język wyjściowego tekstu", "S_TR_ASK_NEVER": "Nie pytaj — tłumacz od razu",
		"S_SRCLANG_SUB": "mówisz w nim; określa model rozpoznawania",
		"S_TR_LANGS_SUB": "te języki będą przyciskami na pasku przy wstawianiu",
		"S_TR_UNAVAIL": "%s nie umie tłumaczyć — tekst zostanie w języku źródłowym",
		"S_TR_GET_WHISPER": "Pobierz %s do tłumaczenia (%d MB)",
		"S_TR_STANDIN": "%s nie umie tłumaczyć — pasek zaproponuje %s",
		"S_TR_LOCK": "%s nie można usunąć z listy — to domyślny język wyjściowego tekstu. Wybierz inny język domyślny, a wtedy %s będzie można wykluczyć.",
		"S_TR_LOCK_OK": "Rozumiem",
		"S_TR_ONE": "Zaznaczono kilka języków, ale bez pytania tłumaczenie zawsze pójdzie w jeden — %s (domyślny język wyjściowy). Pozostałe zostaną zaznaczone, ale wyłączone.",
		"S_TR_NOMODEL": "%s nie umie tłumaczyć. Jeśli kontynuujesz, tłumaczenie zostanie wyłączone i niedostępne, dopóki pracuje ten model.",
		"S_TR_CONFIRM": "Potwierdź",
		"S_TR_ASK_ALWAYS": "Pytaj za każdym razem", "S_TR_ASK_TIMEOUT": "Pytaj, z limitem czasu", "S_TR_SECONDS": "Limit, s",
		"S_TR_LANGS": "Języki w oknie dialogowym",
		"S_LLM_HINT": "Zaznaczone profile działają po kolei, z góry na dół, przy zwykłym dyktowaniu. Nic nie zaznaczono — tekst wstawia się bez zmian.",
		"S_PROF_ADD": "Dodaj", "S_PROF_NAME": "Nazwa", "S_PROF_PROMPT": "Prompt", "S_PROF_TEST": "Test",
		"S_HOTKEY": "Skrót klawiszowy", "S_CHANGE": "Zmień…", "S_UILANG": "Język interfejsu", "S_AUTO": "Jak w systemie",
		"S_SEC_SOUND": "Dźwięk", "S_BEEP": "Sygnały dźwiękowe", "S_SOUND": "Dźwięk sygnału",
		"S_SND_SPEECH": "Głos Windows", "S_SND_CHIME": "Dzwonek", "S_SND_SOFT": "Miękki", "S_SND_MARIMBA": "Marimba",
		"S_SND_BLIP": "Blip", "S_SND_POP": "Pop",
		"S_AUTOENTER": "Naciśnij Enter po wstawieniu (auto-wysyłka)", "S_RESTORE": "Przywróć schowek po wstawieniu",
		"S_NAV_HISTORY": "Historia", "S_HIST_ON": "Przechowuj historię dyktowań", "S_HIST_ON_SUB": "tylko tekst, na tym komputerze; dźwięk nigdy nie jest zapisywany",
		"S_HIST_DAYS": "Ile dni przechowywać", "S_HIST_MAX": "Ile wpisów przechowywać",
		"S_HIST_SKIP": "Nigdy nie zapisuj z tych programów", "S_HIST_SKIP_SUB": "po przecinku: keepass.exe, 1password.exe", "S_SKIP_ADD_DLG": "Dodawanie programu", "S_SKIP_EDIT_DLG": "Edycja programu", "S_SKIP_NAME": "Nazwa programu", "S_SKIP_NAME_SUB": "Nazwa pliku bez ścieżki: keepass.exe. Gwiazdka na końcu łapie wszystkie wersje: 1password*", "S_SKIP_OPEN": "Programy otwarte teraz", "S_SKIP_REFRESH": "Odśwież listę", "S_SKIP_PICKED": "Wybrano %d z %d", "S_SKIP_NONE": "Nic nie wybrano", "S_SKIP_EMPTY": "Lista jest pusta — historia zapisuje się ze wszystkich programów", "S_SKIP_ADD_BTN": "Dodaj program", "S_SKIP_HINT": "To, co dyktujesz do tych programów, nie trafia do historii. Samo wklejanie działa jak zwykle.",
		"S_HIST_LIST": "Wpisy", "S_HIST_CLEAR": "Wyczyść", "S_HIST_TILL": "do %s", "S_HIST_TILL1": "do jutra", "S_HIST_TILL_FULL": "Zostanie usunięte %s — przechowywanie %s", "S_HIST_LIST_HINT": "To, co podyktowano: skopiować, wkleić do dowolnego okna lub usunąć.", "S_HIST_COPY": "Kopiuj",
		"S_HIST_KEEP": "Jak długo przechowywać",
		"S_UNIT_MIN": "minut",
		"S_UNIT_HOUR": "godzin",
		"S_UNIT_DAY": "dni",
		"S_HIST_FIND": "Szukaj w historii…", "S_HIST_EMPTY": "Na razie brak historii", "S_HIST_ASK": "Usunąć całą historię dyktowań?",
		"S_SEC_CMD": "Komendy głosowe", "S_CMD_HINT": "To, co powiesz, zamienia się w złamanie wiersza, znak, anulowanie, usunięcie ostatniego wstawienia albo formatowanie frazy, zamiast trafić do tekstu. Rozpoznawane jako całe słowa, stosowane od góry do dołu, po zamianach; komendy formatowania działają na końcu dyktowania.",
		"S_CMD_ADD": "Dodaj komendę", "S_CMD_PRESET": "Dodaj typowe", "S_CMD_PH": "fraza, którą wypowiesz",
		"S_CMD_NEWLINE": "złamanie wiersza", "S_CMD_PARAGRAPH": "nowy akapit", "S_CMD_TEXT": "wstawić tekst", "S_CMD_CANCEL": "anulować dyktowanie",
		"S_CMD_TEXT_PH": "co wstawić", "S_CMD_EMPTY": "Na razie brak komend", "S_CMD_DEL": "Usuń komendę",
		"S_CMD_P_NEWLINE": "nowy wiersz", "S_CMD_P_PARAGRAPH": "nowy akapit", "S_CMD_P_CANCEL": "anuluj",
		"S_CMD_UNDO": "usunąć ostatnie wstawienie", "S_CMD_HEADING": "zrobić nagłówek", "S_CMD_LIST": "zrobić listę",
		"S_CMD_CAPITAL": "wielka pierwsza litera", "S_CMD_QUOTES": "ująć w cudzysłów", "S_CMD_NOSTOP": "usunąć kropkę na końcu",
		"S_CMD_HEADING_PH": "znak przed nagłówkiem, np. #", "S_CMD_LIST_PH": "słowa łączące ostatni punkt, np. i", "S_CMD_QUOTES_PH": "znak otwierający i zamykający, np. „”",
		"S_CMD_END_NOTE": "Powiedz na końcu dyktowania; powiedziana osobno, komenda sformatuje następne.",
		"S_CMD_UNDO_NOTE": "Powiedz osobno. Usuwa ostatnie wstawienie, jeśli od tamtej pory nic nie wpisano ani nie kliknięto, a okno jest to samo; tekst, który już tam był, nigdy nie jest ruszany.",
		"S_CMD_P_UNDO": "usuń to", "S_CMD_P_HEADING": "jako nagłówek", "S_CMD_P_LIST": "jako lista", "S_CMD_P_CAPITAL": "wielką literą",
		"S_CMD_P_QUOTES": "w cudzysłowie", "S_CMD_P_NOSTOP": "bez kropki", "S_CMD_P_AND": "i, oraz", "S_CMD_P_MARKS": "„”",
		"S_SEC_REPLACE": "Zamiany po rozpoznaniu", "S_REPLACE_HINT": "To, co zostało źle usłyszane, staje się tym, co miałeś na myśli — zaraz po rozpoznaniu, przed promptami. Stosowane od góry do dołu.",
		"S_REPL_WHOLE_FULL": "Tylko całe słowa", "S_REPL_CASE_FULL": "Uwzględniaj wielkość liter", "S_CMD_ACTION": "Działanie",
		"S_FM_ADD": "Dodaj",
		"S_TIP_REPL_LANG": "Reguła działa tylko, gdy dyktujesz w wybranym języku. „wszystkie języki” — działa zawsze.",
		"S_TIP_REPL_CASE": "Wielkość liter ma znaczenie: „git” i „Git” to różne słowa. Wyłączone — wielkość liter jest pomijana.",
		"S_TIP_REPL_WHOLE": "Zamiana działa tylko, gdy tekst stoi jako osobne słowo. Wyłączone — trafia też wewnątrz innych słów.",
		"S_TIP_CMD_ACTION": "Co się stanie, gdy wypowiesz frazę: nowa linia, nowy akapit, własny tekst, anulowanie dyktowania, usunięcie ostatniego wstawienia albo formatowanie frazy — nagłówek, lista, wielka litera, cudzysłów lub bez kropki.",
		"S_LIST_FILTER_PH": "szukaj…",
		"S_REPL_DEL": "Usuń zamianę",
		"S_LIST_NOTHING": "Nic nie znaleziono: „%s”",
		"S_FM_T_REPL_ADD": "Dodawanie zamiany", "S_FM_T_REPL_EDIT": "Edycja zamiany",
		"S_FM_T_CMD_ADD": "Dodawanie polecenia", "S_FM_T_CMD_EDIT": "Edycja polecenia",
		"S_MT_DEL": "Usuwanie modelu", "S_MT_DEL_PROMPT": "Usuwanie promptu", "S_MT_DL": "Pobieranie modelu",
		"S_MT_TR_OFF": "Wyłączenie tłumaczenia", "S_MT_TR_ONE": "Tłumaczenie bez pytania", "S_MT_TR_LOCK": "Domyślny język tekstu",
		"S_MT_REMOTE": "Zdalny serwer", "S_MT_POST": "Zewnętrzny serwer", "S_MT_HIST": "Czyszczenie historii",
		"S_MT_RESET": "Reset ustawień", "S_MT_EXE": "Ścieżka serwera",
		"S_DICT_ADD": "Dodaj słowo", "S_FM_T_DICT_ADD": "Dodawanie słowa", "S_DICT_EMPTY": "Brak słów",
		"S_DICT_ADD_PH": "słowo lub kilka po przecinku",
		"S_DICT_NOMODEL": "Bieżący model %s nie obsługuje słownika — czytają go tylko modele Whisper.",
		"S_OV_FREE": "Własne miejsce", "S_OV_FREE_SUB": "pasek można przeciągnąć gdziekolwiek",
		"S_OVPOS_DRAG_SUB": "przeciągnij pasek myszą — stanie gdziekolwiek",
		"S_OVMON_N": "Ekran %d",
		"S_POST_ENABLE": "Włącz przetwarzanie końcowe",
		"S_API_SUM_URL": "adres", "S_API_SUM_MODEL": "model", "S_API_SUM_KEY": "klucz", "S_API_SUM_TIMEOUT": "oczekiwanie",
		"S_API_SUM_STATE": "stan", "S_API_NO_MODEL": "nie podano",
		"S_API_NONE": "nieskonfigurowany — przetwarzanie idzie lokalnie",
		"S_POSTAPI_SETUP": "Skonfiguruj", "S_API_EDIT": "Zmień", "S_API_KEY_DEL": "Usuń klucz", "S_API_DLG": "Serwer zewnętrzny",
		"S_LLM_BLOCK": "Zainstalowane modele", "S_LLM_IN_MEM": "w pamięci", "S_LLM_EJECT": "Zwolnij z pamięci", "S_LLM_FOUND": "znaleziono %d", "S_LLM_NOSEARCH": "nie szukano", "S_LLM_SEARCH_HINT": "Wpisz nazwę modelu i naciśnij „Szukaj”", "S_LLM_INSTALLED": "zainstalowane",
		"S_LLM_SUM_MODEL": "model", "S_LLM_SUM_SIZE": "rozmiar", "S_LLM_SUM_COUNT": "zainstalowano", "S_LLM_SUM_RAM": "pamięć",
		"S_LLM_NOPICK": "nie wybrano", "S_NO_PROMPTS": "Brak promptów", "S_PROF_DRAG": "przeciągnij, aby zmienić kolejność",
		"S_PROF_NAME_PH": "jak nazwać prompt", "S_PROF_TEST_PH": "wpisz zdanie do sprawdzenia",
		"S_PF_NEW": "Nowy prompt", "S_PF_EDIT": "Edycja promptu",
		"S_POST_NO_MODEL": "włączone, ale nie wybrano modelu", "S_POST_NO_API": "włączone, ale serwer nie jest skonfigurowany", "S_POST_BAD": "serwer nie odpowiedział: %s", "S_POST_NO_PROMPT": "włączone, ale nie zaznaczono żadnego promptu", "S_API_TEST": "Test połączenia", "S_API_TEST_RUN": "Sprawdzam…", "S_API_TEST_OK": "Serwer odpowiedział", "S_API_CLEAR": "Wyczyść", "S_API_CLEAR_ASK": "Usunąć adres, model i klucz serwera zewnętrznego? Przetwarzanie wróci do modelu lokalnego.", "S_RAM_AVAIL": "Dostępna pamięć: %s GB z %s GB", "S_RAM_OF": "%s GB z %s GB",
		"S_REPL_ADD": "Dodaj zamianę", "S_REPL_FROM_PH": "git hub", "S_REPL_TO_PH": "GitHub",
		"S_REPL_WHOLE": "całe słowa", "S_REPL_CASE": "wielkość liter", "S_REPL_EMPTY": "Na razie brak zamian",
		"S_PASTE_DELAY": "Opóźnienie przed wstawieniem", "S_PASTE_DELAY_SUB": "gdy program nie zdąża przyjąć tekstu",
		"S_OVPOS": "Gdzie pokazywać pasek", "S_OVPOS_SUB": "przy kursorze — obok miejsca pisania; jeśli aplikacja go nie pokazuje, obok wskaźnika myszy",
		"S_OVPOS_CARET": "Przy kursorze",
		"S_OVTEXT": "Pokazywać rozpoznany tekst", "S_OVTEXT_SUB": "na pasku po wstawieniu, zamiast liczby znaków",
		"S_OVERLAY": "Pokazuj pasek", "S_OVERLAY_SUB": "podczas dyktowania ekran pokazuje, że trwa nagrywanie", "S_TYPEMODE": "Wpisywanie znak po znaku",
		"S_RECLANG": "Język mowy źródłowej", "S_RECAUTO": "Auto",
		"S_LANG_KEY": "Własny skrót", "S_LANG_KEY_SET": "Przypisz…", "S_LANG_KEY_CLEAR": "Usuń skrót", "S_LANG_KEY_HINT": "Przytrzymaj go, aby dyktować w tym języku jego modelem. Główny skrót nadal używa języka mowy źródłowej wybranego wyżej.",
		"S_DL": "Pobierz", "S_DEL": "Usuń",
		"S_M_BASE": "szybki, słabe komputery", "S_M_SMALL": "zrównoważony", "S_M_MED": "Whisper dla każdego języka; ten, który tłumaczy", "S_M_TURBO": "najlepsza dokładność na CPU", "S_M_GIGAAM": "dokładniejszy po rosyjsku, sam stawia interpunkcję", "S_M_PARAKEET": "25 języków europejskich, sama stawia interpunkcję",
		"S_THREADS":  "Wątki CPU", "S_MINMS": "Min. nagranie, ms", "S_MAXSEC": "Maks. nagranie, s",
		"S_AUTOSTART": "Uruchamiaj whisper-server automatycznie", "S_PORT": "Port", "S_SERVEREXE": "Ścieżka whisper-server", "S_SERVEREXE_SUB": "wypełnia się sama; zmieniaj tylko, jeśli serwer leży gdzie indziej", "S_EXE_RESET": "Przywróć", "S_EXE_WARN": "Aplikacja znajduje whisper-server obok siebie. Przy ręcznie wpisanej ścieżce po przeniesieniu folderu rozpoznawanie przestanie się uruchamiać. Zmienić?", "S_RESET_ALL": "Przywróć ustawienia", "S_RESET_ALL_SUB": "wszystko wraca do fabrycznych, poza modelami i historią", "S_RESET_ALL_BTN": "Przywróć", "S_RESET_ALL_ASK": "Przywrócić wszystkie ustawienia fabryczne? Modele, historia i prompty zostają.", "S_RELOAD_CFG": "Wczytaj config.json ponownie", "S_RELOAD_CFG_SUB": "jeśli plik był zmieniany ręcznie", "S_RELOAD_CFG_BTN": "Wczytaj", "S_UPD_FOUND": "Jest wersja %s", "S_THEME": "Kolor", "S_THEME_SUB": "kolor okna, paska i ikony w zasobniku", "S_THEME_GREEN": "Zielony", "S_THEME_AMBER": "Bursztynowy", "S_THEME_BLUE": "Niebieski", "S_THEME_PINK": "Różowy", "S_THEME_EDITOR": "Edytor", "S_THEME_NEON": "Neon", "S_WND_MAX": "Na cały ekran", "S_WND_RESTORE": "Poprzedni rozmiar", "S_WND_MIN": "Ukryj w zasobniku", "S_WND_CLOSE": "Zamknij okno", "S_SKIN": "Wygląd", "S_SKIN_SUB": "krój pisma, kształty, efekty i animacja", "S_SKIN_TERMINAL": "Terminal", "S_SKIN_SOFT": "Miękki", "S_SKIN_PAPER": "Dokument", "S_SKIN_FLUENT": "Fluent", "S_SKIN_STUDIO": "Studio",
		"S_SERVERURL": "Serwer zewnętrzny (URL)", "S_URLHINT": "Jeśli ustawiony, lokalny serwer nie startuje",
		"S_STT_SRV": "Serwer rozpoznawania",
		"S_STT_SRV_HINT": "Modele Whisper uruchamia osobny program. Może działać na tym komputerze albo na innym — wybierz, którego użyć.",
		"S_SRV_LOCAL": "Na tym komputerze",
		"S_SRV_REMOTE": "Na innym komputerze",
		"S_SRV_REMOTE_HINT": "Ten sam whisper-server, uruchomiony gdzie indziej: serwer domowy, komputer z kartą graficzną, maszyna obok.",
		"S_SRV_K_AUTO": "autostart",
		"S_SRV_K_FILE": "plik",
		"S_SRV_K_ADDR": "adres",
		"S_SRV_K_CHECK": "ostatni test",
		"S_SRV_NEAR": "whisper-server.exe obok aplikacji",
		"S_SRV_NOADDR": "nie podano",
		"S_SRV_NOCHECK": "nie sprawdzano",
		"S_SRV_LOCAL_DLG": "Lokalny serwer rozpoznawania",
		"S_SRV_ADDR": "Adres serwera",
		"S_SRV_ADDR_SUB": "adres whisper-server na drugiej maszynie, razem z portem",
		"S_SRV_ON": "włączony",
		"S_SRV_OFF": "wyłączony",
		"S_SRV_K_THREADS": "wątki CPU",
		"S_SRV_K_PORT": "port",
		"S_SRV_DOWN": "Rozpoznawanie niedostępne",
		"S_SRV_DOWN_WHY": "zdalny serwer rozpoznawania nie jest skonfigurowany — podaj adres w ustawieniach",
		"S_SRV_DOWN_GO": "Otwórz ustawienia serwera",
		"S_SRV_WARN_NOW": "Dyktowanie teraz nie działa: wybrany jest serwer zdalny, ale nie podano jego adresu.",
		"S_SRV_WARN_LATER": "Gdy zostanie wybrany model Whisper, rozpoznawanie nie zadziała: brak adresu serwera zdalnego.",
		"S_SAVED":      "Zapisano",
		"S_ABOUT_HTML": "<p><b>Głos → tekst w pozycji kursora.</b></p><p>Ustaw kursor, przytrzymaj skrót, mów, puść — tekst zostanie wstawiony.</p><p>W pełni lokalnie i offline. Technologie: <b>Go + WinAPI</b>, <b>WebView2</b>, <b>whisper.cpp</b>, <b>llama.cpp</b>, <b>miniaudio</b>; modele z Hugging Face.</p><p>Logi nigdy nie przekraczają ~2 MB.</p>",
		  "S_SEARCH": "Znajdź ustawienie…",
		"S_GRP_GENERAL": "Ogólne", "S_GRP_SPEECH": "Przetwarzanie mowy", "S_GRP_INFO": "Informacje", "S_NAV_POST": "Obróbka końcowa", "S_NAV_HELP": "Pomoc", "S_NAV_CONTACTS": "Kontakty", "S_HIST_ADD": "Dodaj", "S_CONTACT_MAIL": "E-mail", "S_DICT_MODEL": "Model rozpoznawania", "S_LIB_ACC": "dokładność", "S_LIB_SPD": "szybkość",
		"S_HELP_TOC": "Na tej stronie",
		"S_HELP_TOC_SHOW": "Pokaż spis treści — okno stanie się szersze",
		"S_HELP_TOC_HIDE": "Ukryj spis treści i przywróć szerokość okna",
		"S_CONTACT_TITLE": "Kontakt",
		"S_ABOUT_DEPS": "Moduły zewnętrzne",
		"S_ABOUT_DEPS_HINT": "Cudzy kod wbudowany w aplikację i jego licencje. Kliknięcie nazwy otwiera stronę projektu.",
		"S_DEP_WHISPER": "uruchamia modele Whisper",
		"S_DEP_LLAMA": "obróbka tekstu, modele GGUF, tłumaczenie napisów na karcie graficznej (llama-server-gpu.exe)",
		"S_DEP_VULKAN": "nagłówki i biblioteka importu silnika dla karty graficznej; samo środowisko Vulkan przychodzi ze sterownikiem grafiki",
		"S_DEP_BERGAMOT": "lekki silnik tłumaczenia na procesorze (fast-translator.exe) i jego pakiety językowe",
		"S_DEP_SHERPA": "silnik GigaAM, Parakeet, Canary, Qwen, Moonshine",
		"S_DEP_GGML": "biblioteka tensorów w whisper.cpp i llama.cpp",
		"S_DEP_ONNX": "uruchamia modele w sherpa-onnx, a jako onnxruntime.dll obok programu — model końca zdania w punct-engine.exe",
		"S_DEP_WEBVIEW": "okno ustawień na WebView2",
		"S_DEP_WV2RT": "składnik Windows rysujący to okno",
		"S_DEP_MALGO": "przechwytywanie dźwięku z mikrofonu",
		"S_DEP_MINIAUDIO": "warstwa audio w malgo",
		"S_DEP_WS": "połączenie z sherpa-server",
		"S_DEP_XSYS": "wywołania WinAPI z Go",
		"S_DEP_WINLOADER": "ładowanie DLL w go-webview2",
		"S_DEP_PLEX": "czcionka interfejsu",
		"S_DEP_HF": "katalog, z którego pobierane są modele",
		"S_CONTACT_HINT": "Osobiste pytanie — na e-mail. Błąd albo pomysł lepiej zapisać w repozytorium: tam widzą go wszyscy i widać, co z nim zrobiono.",
		"S_CONTACT_REPO": "Repozytorium",
		"S_CONTACT_ISSUES": "Błędy i pomysły",
		"S_CONTACT_WRITE": "Napisz",
		"S_CONTACT_OPEN": "Otwórz",
		"S_CONTACT_REPORT": "Zgłoś",
		"S_CONTACT_COPY": "Kopiuj",
		"S_CONTACT_MAIL_WHY": "Pytanie nie dla wszystkich: ustawienie, praca, coś osobistego.",
		"S_CONTACT_REPO_WHY": "Kod programu, wszystkie wersje i jak go samemu zbudować.",
		"S_CONTACT_ISSUES_WHY": "Błąd albo pomysł na widoku wszystkich, z odpowiedzią i tym, co zrobiono.",
		"S_STATE_ACTIVE": "Rozpoznaje",
		"S_STATE_USED": "Modele w użyciu",
		"S_STATE_INST": "Zainstalowane lokalnie",
		"S_STATE_INST_SUB": "modele na dysku, gotowe do przypisania",
		"S_PRESETS": "Który model dla którego języka",
		"S_PRESETS_HINT": "Model z wiersza «Auto» obsługuje wszystkie języki bez własnego modelu — na liście są szare. Kliknij język, aby nadać mu własny. Ten sam model rozpoznaje też, w jakim języku mówisz, gdy język źródłowy nie jest ustawiony.",
		"S_MFOLDER": "Własny model",
		"S_DICT_SAVE": "Zapisz",
		"S_OWNM_SUB": "Dodaj lokalny model rozpoznawania mowy",
		"S_OWNM_ONEFILE": "Jeden plik",
		"S_OWNM_FOLDERF": "Folder z plikami modelu",
		"S_OWNM_S1": "Otwórz folder modeli",
		"S_OWNM_S1S": "Folder docelowy:",
		"S_OWNM_S2": "Skopiuj model",
		"S_OWNM_S2S": "Wybierz jedną z obsługiwanych struktur",
		"S_OWNM_S3": "Uruchom aplikację ponownie",
		"S_OWNM_S3S": "Model pojawi się dla języków, które obsługuje",
		"S_AS_AUTO": "jak automatyczne wykrywanie",
		"S_REC_CHIP": "polecany",
		"S_BACK_AUTO": "Wróć do automatycznego wykrywania",
		"S_LANGS_COUNT": "języków: %d",
		"S_LANGS_UNKNOWN": "języki: nieznane",
		"S_TR_EN": "tłumaczy na %d języków",
		"S_TR_LIST": "tłumaczy: %s",
		"S_DL_GOING": "pobieranie:",
		"S_OPEN_FOLDER": "Otwórz folder",
		"S_UNLOAD_GO": "Wyładuj",
		"S_UNLOADED": "Wyładowano",
		"S_NOT_FOR_LANG": "%s nie rozpoznaje tego języka",
		"S_MANUAL_NOTE": "Nie można pobrać z aplikacji — licencja zabrania rozpowszechniania. Pobierz archiwum samodzielnie i rozpakuj do models/moonshine-uk.",
		"S_MANUAL_LINK": "Pobierz samodzielnie",
		"S_HF_FIT": "tylko pasujące do tego komputera",
		"S_HF_HIDDEN": "ukryte: %s",
		"S_WIZ_SKIP_DL": "Pobierz później",
		"S_WIZ_SKIP_NOTE": "Bez modelu dyktowanie nie zadziała. Pobierzesz go w zakładce „Modele”.",
		"S_M_GIGAAM2": "poprzednia generacja rosyjskiego modelu: ta sama szybkość, ale bez interpunkcji",
		"S_M_MOONUK": "ukraiński model Moonshine: szybki i lekki, bez interpunkcji",
		"S_M_LOCAL": "znaleziony w folderze models; właściwości nieznane, dlatego bez pasków",
		"S_ALL_LANGS": "wszystkie języki",
		"S_NAV_LIBRARY": "Modele",
		"S_LIB_COUNT": "one:%d model|few:%d modele|many:%d modeli|other:%d modelu",
		"S_LIB_NONE": "Nic jeszcze nie zainstalowano.",
		"S_LIB_GET": "Modele do pobrania",
		"S_LIB_GET_ASR": "Do dyktowania i napisów — modele, które zamieniają głos w tekst.",
		"S_LIB_GET_TRM": "Do tłumaczenia napisów — modele tłumaczenia, polecamy %s.",
		"S_LIB_GET_MOVE": "Pobrany model przechodzi do „Zainstalowane modele”.",
		"S_LIB_GET_ALL": "Wszystko z listy programu jest już zainstalowane.",
		"S_LIB_HF": "Wyszukiwanie na Hugging Face",
		"S_LIB_HF_HINT": "Do obróbki końcowej — modele, które poprawiają tekst. Znajdź model i pobierz go: pojawi się w „Zainstalowane modele”, a włącza się go w zakładce „Obróbka końcowa”.",
		"S_LIB_USE_DICT": "używany do dyktowania: %s",
		"S_LIB_USE_DICT_SUBS": "używany do dyktowania: %s, i do napisów",
		"S_LIB_USE_SUBS": "używany do napisów",
		"S_LIB_USE_POST": "używany do obróbki końcowej",
		"S_LIB_USE_TR": "używany do tłumaczenia napisów",
		"S_LIB_UNUSED": "nieużywany",
		"S_LIB_TURN_ON": "włączyć:",
		"S_LIB_DEL_USED": "Model „%s” jest teraz %s. Usunąć go? Trzeba będzie tam wybrać inny model.",
		"S_LIB_DEL_LANGS": "Model „%s” jest teraz %s. Usunąć go? Zamiast niego będzie działać model „Auto”.",
		"S_LIB_DEL_NOAUTO": "Model „%s” jest teraz %s. Usunąć go? Model „Auto” nie jest zainstalowany — dyktowanie w tych językach nie zadziała, dopóki go nie pobierzesz.",
		"S_LIB_DEL_AUTO": "Model „%s” jest teraz %s. Usunąć go? „Auto” przejdzie na %s.",
		"S_LIB_DEL_LAST": "Model „%s” jest teraz %s. Usunąć go? Na tym komputerze nie ma innego modelu rozpoznawania — dyktowanie nie zadziała, dopóki nie pobierzesz nowego.",
		"S_JUMP_BLOCK": "Zakładka „%s”, blok „%s”",
		"S_JUMP_CARD": "Zakładka „%s”, karta „%s”",
		"S_TERMS_PLATE": "Warunki korzystania ↗",
		"S_HF_CLEAR": "Wyczyść",
		"S_HF_HAVE": "zainstalowany",
		"S_LANG_GET_OTHER": "Pobierz inny model:",
		"S_LANG_NONE": "Na tym komputerze nie ma pasujących modeli.",
		"S_NOT_INST_SIZE": "nie zainstalowany · %s",
		"S_POST_FIND": "Znajdź i pobierz inny model:",
		"S_POST_DROP": "Usuń niepotrzebny:",
		"S_POST_NONE": "Na tym komputerze nie ma modelu redaktora.",
		"S_POST_FIND_ONE": "Znajdź i pobierz model:",
		"S_RAM_ABOUT": "≈%s pamięci",
		"S_OVPOS_SCHEME_SUB": "kliknij ekran — pasek stanie w tym miejscu",
		"S_OVDRAG": "Przeciągnij, gdzie chcesz",
		"S_OVMON": "Ekran",
		"S_OVMON_SUB": "na którym monitorze pokazywać pasek",
		"S_OVMON_CURSOR": "Ekran z kursorem",
		"S_M_NEMOTRON": "pisze w trakcie mowy: tekst pojawia się na pasku na żywo; 40 języków, sama stawia interpunkcję",
		"S_M_TINY": "najmniejszy i najszybszy, dla bardzo słabych komputerów; wyraźnie mniej dokładny",
		"S_STATE_LOADED": "Teraz w pamięci",
		"S_STATE_WEEK": "W tym tygodniu",
		"S_ST_SUMMARY": "Podsumowanie", "S_ST_OVERLAY": "Pasek na ekranie", "S_ST_BEEP": "Sygnał dźwiękowy", "S_ST_AUTORUN": "Start z Windows", "S_ST_POST": "Przetwarzanie", "S_ST_LOCAL": "lokalnie", "S_ST_CHECKED": "sprawdzono %s", "S_ST_GB": "%s GB", "S_ST_MB": "%s MB", "S_ST_ON_M": "włączony", "S_ST_OFF_M": "wyłączony", "S_ST_MIC_OK": "sygnał w normie", "S_ST_MIC_BAD": "mikrofon milczy", "S_ST_CHECK": "Sprawdź", "S_ST_RECOG": "rozpoznaje %s", "S_ST_VER": "Wersja %s", "S_ST_LATEST": "najnowsza", "S_ST_OUTDATED": "nieaktualna", "S_ST_UPD_OK": "masz najnowszą wersję", "S_ST_UPD_DL": "Pobieram aktualizację…",
		"S_ST_QUICK": "Szybkie ustawienia",
		"S_ST_MODELS": "Modele",
		"S_ST_READY": "Gotowe do dyktowania",
		"S_ST_OFF": "Wyłączone w zasobniku",
		"S_ST_OFF_SUB": "skrót nic nie robi, dopóki go nie włączysz",
		"S_ST_ENABLE": "Włącz",
		"S_ST_GOTO": "Otwórz to ustawienie na jego karcie",
		"S_NAV_STATS": "Statystyki",
		"S_STATS_TODAY": "Dziś",
		"S_STATS_CARD_EMPTY": "Na razie żadnego dyktowania. Tu zobaczysz, ile podyktowano i ile czasu zaoszczędzono.",
		"S_STATS_AT_WPM": "one:przy %d słowie na minutę|few:przy %d słowach na minutę|many:przy %d słowach na minutę|other:przy %d słowa na minutę",
		"S_STATS_SUMMARY": "Łącznie",
		"S_STATS_PERIOD": "Okres",
		"S_STATS_PALL": "Cały czas",
		"S_STATS_PW": "Tydzień",
		"S_STATS_PM": "Miesiąc",
		"S_STATS_PQ": "Kwartał",
		"S_STATS_PH": "Pół roku",
		"S_STATS_PY": "Rok",
		"S_STATS_PCUSTOM": "Własny okres",
		"S_STATS_IN_W": "Ostatni tydzień",
		"S_STATS_IN_M": "Ostatni miesiąc",
		"S_STATS_IN_Q": "Ostatni kwartał",
		"S_STATS_IN_H": "Ostatnie pół roku",
		"S_STATS_IN_Y": "Ostatni rok",
		"S_STATS_IN_ALL": "Cały czas",
		"S_STATS_FROM": "od",
		"S_STATS_TO": "do",
		"S_STATS_FROM_A": "Początek okresu",
		"S_STATS_TO_A": "Koniec okresu",
		"S_STATS_BYWEEK": "Według tygodni",
		"S_STATS_BYMONTH": "Według miesięcy",
		"S_STATS_BYWEEK_HINT": "Słowa na tydzień; bieżący tydzień jest wyróżniony",
		"S_STATS_CAL": "Wybierz datę",
		"S_STATS_CAL_PREV": "Poprzedni miesiąc",
		"S_STATS_CAL_NEXT": "Następny miesiąc",
		"S_STATS_CAL_TODAY": "Dziś",
		"S_STATS_WEEK_TIP": "Tydzień %s: %s",
		"S_STATS_F_COUNT": "Dyktowania",
		"S_STATS_F_WORDS": "Słowa",
		"S_STATS_F_SPEECH": "Minuty mowy",
		"S_STATS_F_SAVED": "Zaoszczędzone",
		"S_STATS_PER": "one:≈ %d słowo na raz|few:≈ %d słowa na raz|many:≈ %d słów na raz|other:≈ %d słowa na raz",
		"S_STATS_TODAY_N": "dziś %s",
		"S_STATS_WPM": "one:%d słowo na minutę|few:%d słowa na minutę|many:%d słów na minutę|other:%d słowa na minutę",
		"S_STATS_WPM_LBL": "Gdyby pisać",
		"S_STATS_WPM_SUB": "czas pisania minus czas mówienia",
		"S_STATS_WHY": "pisanie %s − mowa %s",
		"S_STATS_WHY_NONE": "pisanie %s trwa nie dłużej niż mowa %s",
		"S_STATS_BYDAY": "Według dni",
		"S_STATS_BYDAY_HINT": "Słowa na dzień; dzisiejszy dzień jest wyróżniony",
		"S_STATS_BYMONTH_HINT": "Słowa na miesiąc; bieżący miesiąc jest wyróżniony",
		"S_STATS_LANGS": "Języki",
		"S_STATS_LANGS_HINT": "Udział słów w każdym języku",
		"S_STATS_APPS": "Programy",
		"S_STATS_APPS_HINT": "Gdzie dyktowano: udział słów",
		"S_STATS_OTHER": "Inne",
		"S_STATS_SPEED": "Szybkość",
		"S_STATS_SPEED_HINT": "Ile średnio czeka się na tekst po zwolnieniu klawiszy",
		"S_STATS_SUBS": "Napisy",
		"S_STATS_LISTENED": "Słuchano",
		"S_STATS_TRANSLATED": "Tłumaczono",
		"S_STATS_TR_SHARE": "%s czasu",
		"S_STATS_PAIRS_HINT": "Tłumaczenie według par języków",
		"S_STATS_PRIVACY": "Statystyki są przechowywane tylko na tym komputerze: liczby na dzień, bez tekstu dyktowań.",
		"S_STATS_RESET": "Wyzeruj statystyki",
		"S_STATS_RESET_ASK": "Wyzerować wszystkie statystyki? Liczby ze wszystkich dni zostaną usunięte i nie da się ich przywrócić.",
		"S_MT_STATS": "Zerowanie statystyk",
		"S_STATS_EMPTY_TITLE": "Na razie żadnego dyktowania",
		"S_STATS_EMPTY_SUB": "Przytrzymaj skrót klawiszowy i mów. Po pierwszym dyktowaniu pojawią się tu słowa na dzień, języki, programy i szybkość rozpoznawania.",
		"S_STATS_WORDS": "one:%d słowo|few:%d słowa|many:%d słów|other:%d słowa",
		"S_STATS_DICTS": "one:%d dyktowanie|few:%d dyktowania|many:%d dyktowań|other:%d dyktowania",
		"S_STATS_SEC": "%s s",
		"S_STATS_H": "%s h",
		"S_STATS_M": "%s min",
		"S_STATS_HM": "%s h %s min",
		"S_ST_HOTKEY_GO": "Zmień skrót",
		"S_ST_UPD_LAST": "Wersja %s — najnowsza",
		"S_ST_UPD_HAVE": "Dostępna wersja %s",
		"S_ST_MEM": "Wolne %s GB z %s",
		"S_ST_MEM_SUB": "w pamięci: %s · na dysku: %s, %s GB",
		"S_ST_MEM_NONE": "nic",
		"S_ST_LANG": "Język mowy",
		"S_ST_ASR": "Rozpoznawanie",
		"S_ST_ON": "włączone",
		"S_ST_OFF_W": "wyłączone",
		"S_ST_ON_F": "włączona",
		"S_ST_OFF_F": "wyłączona",
		"S_ST_ACTIVE": "aktywna",
		"S_ST_IDLE": "nie uruchamia się",
		"S_ST_DISK": "na dysku, %s",
		"S_ST_AUTORUN_SUB": "aplikacja nie uruchomi się sama",
		"S_ST_OVERLAY_SUB": "widoczny podczas nagrywania",
		"S_REPL_LANG": "Język reguły",
		"S_REPL_LANG_ALL": "wszystkie języki",
		"S_M_CANARY": "angielski, niemiecki, hiszpański, francuski — i sam tłumaczy między nimi",
		"S_M_QWEN3": "około 30 języków, sam stawia interpunkcję; najcięższy i najdokładniejszy w katalogu",
		"S_POSTAPI": "Serwer zewnętrzny",
		"S_POST_HINT": "Poprawia rozpoznany tekst według promptów: usuwa słowa-wypełniacze, naprawia interpunkcję, zmienia styl. Wyłączone — tekst wstawiany jest tak, jak rozpoznano.",
		"S_POST_MODEL": "Model",
		"S_SRC_LOCAL": "Lokalny",
		"S_SRC_USED": "w użyciu",
		"S_HF_GO": "Szukaj",
		"S_POSTAPI_HINT": "Domyślnie puste — cała obróbka działa lokalnie. Wpisz adres, a prompty wykona serwer zewnętrzny: OpenAI, Groq, własny vLLM — cokolwiek ze zgodnym API.",
		"S_POSTAPI_URL": "Adres",
		"S_POSTAPI_URL_SUB": "puste = model lokalny; przykład: https://api.openai.com/v1",
		"S_POSTAPI_MODEL": "Model",
		"S_POSTAPI_KEY": "Klucz API",
		"S_POSTAPI_KEY_SET": "klucz zapisany (zaszyfrowany Windows DPAPI)",
		"S_POSTAPI_KEY_NONE": "brak klucza",
		"S_POSTAPI_SAVE": "Zapisz klucz",
		"S_POSTAPI_TIMEOUT": "Czas oczekiwania", "S_SEC_SHORT": "s",
		"S_POSTAPI_WARN": "⚠ Rozpoznany tekst dyktowań będzie trafiał pod ten adres. Dźwięk nigdy nie wychodzi. Klucz jest przechowywany zaszyfrowany.",
		"S_POSTAPI_ASK": "Wysyłać rozpoznany tekst do %s? Dźwięk zostaje na tym komputerze, ale tekst będzie go opuszczał.",
		"S_POSTAPI_BADGE": "serwer zewnętrzny",
		"S_NOT_INSTALLED": "niezainstalowany",
		"S_NAV_STATE": "Stan", "S_NAV_DICT": "Sterowanie i zachowanie", "S_NAV_MIC": "Mikrofon", "S_NAV_MODELS": "Języki",
		"S_NAV_TEXT": "Reguły", "S_NAV_TR": "Tłumaczenie", "S_NAV_SYSTEM": "System", "S_NAV_ABOUT": "O programie",
		"S_STATE_HINT": "przytrzymaj i mów — tekst trafia tam, gdzie stoi kursor",
		"S_STATE_PROC": "Obróbka tekstu",
		"S_CHANGE_MODEL": "Zmień", "S_PICK_MODEL": "Dobierz", "S_STATE_GET": "Pobierz",
		"S_RETRY": "Spróbuj ponownie", "S_BERR_OPEN": "Otwórz ustawienia serwera",
		"S_STATE_LAST": "Ostatnie dyktowanie", "S_STATE_COPY": "Kopiuj", "S_STATE_MEM": "Pamięć",
		"S_STATE_MEM_SUB": "modele zostają w pamięci, pierwsze zdanie nie czeka",
		"S_HOTMODE":       "Tryb", "S_HOTMODE_HOLD": "przytrzymanie", "S_HOTMODE_TOGGLE": "przełącznik",
		"S_SUB_HOTMODE": "trzymaj klawisze albo naciśnij raz, by zacząć, i raz, by skończyć",
		"S_SILENCE":     "Zatrzymuj po ciszy", "S_SILENCE_MS": "Pauza przed zatrzymaniem, ms",
		"S_SUB_SILENCE": "tryb „przełącznik”: gdy już coś powiesz, pauza kończy nagranie, jakbyś znów nacisnął klawisze",
		"S_SUB_SILENCE_MS": "jak długo możesz milczeć; przed twoimi pierwszymi słowami nagranie nigdy się nie zatrzyma",
		"S_SUB_MINMS":   "pomija przypadkowe naciśnięcia",
		"S_SUB_ENTER":   "od razu wysyła wiadomość",
		"S_SUB_CLIP":    "obrazy i pliki wracają bez zmian",
		"S_SUB_TYPE":    "pomaga tam, gdzie pole nie przyjmuje wklejania",
		"S_SEC_OVERLAY": "Pasek na ekranie",
		"S_MIC_CHECK":   "Sprawdź mikrofon", "S_MIC_CHECK_SUB": "trzy sekundy nagrania i werdykt: poziom, przesterowanie, czy jest mowa", "S_MIC_CHECKING": "Sprawdzam…",
		"S_MCHECK": "Sprawdź zainstalowane modele", "S_MCHECK_SUB": "porównuje pliki z wzorcowymi sumami kontrolnymi; uszkodzony model trzeba usunąć i pobrać ponownie", "S_MCHECK_GO": "Sprawdź", "S_MCHECK_RUN": "Sprawdzam…",
		"S_IDLE_UNLOAD": "Wyładowuj modele przy bezczynności",
		"S_IDLE_UNLOAD_SUB": "jeśli przez wybrany czas nie było ani dyktowania, ani napisów, modele zwalniają pamięć; następne dyktowanie wczyta model ponownie, a tekst pojawi się kilka sekund później",
		"S_IDLE_NEVER": "nie wyładowuj",
		"S_IDLE_5": "po 5 minutach",
		"S_IDLE_10": "po 10 minutach",
		"S_IDLE_30": "po 30 minutach",
		"S_IDLE_60": "po godzinie",
		"S_HIST_INSERT": "Wklej",
		"S_MIC": "Mikrofon", "S_MIC_DEFAULT": "Domyślny systemowy", "S_MIC_REFRESH": "Odśwież listę",
		"S_MIC_LEVEL": "Poziom wejścia", "S_MIC_QUIET": "cisza",
		"S_SUB_THREADS": "więcej wątków nie zawsze znaczy szybciej — zmierz na swoim komputerze",
		"S_SEC_LLM":     "Model redaktora",
		"S_PUNCT":       "Znaki i wielkie litery", "S_SUB_PUNCT": "skąd biorą się znaki interpunkcyjne i wielkie litery",
		"S_PUNCT_MODEL": "z modelu", "S_PUNCT_LLM": "od modelu redaktora", "S_PUNCT_OFF": "usuwać",
		"S_SUB_DICT": "Słownik", "S_SUB_PROMPTS": "Prompty",
		"S_SUB_TRTARGET": "na niego tłumaczony jest tekst; dialog na pasku proponuje go pierwszy",
		"S_REMOTE_ABOUT": "Ustawiony jest serwer zdalny: dźwięk trafia do niego, a obietnica powyżej wtedy nie obowiązuje.",
		"S_UPD":          "Aktualizacje", "S_UPD_CHECK": "Sprawdź aktualizacje", "S_UPD_AUTO": "Sprawdzaj przy starcie",
		"S_SUB_UPD":  "jedyne zapytanie sieciowe poza pobieraniem modeli",
		"S_UPD_NONE": "Masz najnowszą wersję", "S_BADGE_MODELS": "Zainstalowane modele", "S_BADGE_MISS": "Model nie został pobrany", "S_BADGE_SYSTEM": "Ostrzeżenia wymagają uwagi", "S_BADGE_HIST": "Wpisy w historii", "S_LOG_OPEN": "Otwórz dziennik", "S_LOG": "Dziennik", "S_LOG_SUB": "wszystko, co aplikacja o sobie zapisuje", "S_UPD_AVAIL": "Dostępna jest wersja %s.",
		"S_UPD_GO": "Aktualizuj", "S_UPD_ERR": "Sprawdzenie nie powiodło się", "S_UPD_DL": "Pobieranie aktualizacji…",
		"S_SEC_SERVICE": "Usługa", "S_SUB_AUTOSTART": "wyłącz, jeśli sam uruchamiasz serwer",
		"S_SUB_PORT":    "rozpoznawanie samo się przeładuje",
		"S_MODEL_READY": "Model pobrany — wybierz go, żeby przełączyć",
		"S_FIT_OK":      "mieści się", "S_FIT_WARN": "na styk", "S_FIT_BAD": "za mało pamięci", "S_RAM": "Pamięć komputera:",
		"S_HF_PH":       "Nazwa modelu — np. qwen2.5 instruct",
		"S_NO_LLM":      "Nie ma jeszcze żadnego modelu — znajdź go w polu wyszukiwania poniżej.",
		"S_NO_LLM_PROF": "Prompty staną się dostępne, gdy będzie zainstalowany model — blok „Model” u góry tej karty.",
		"S_UPDATED":     "Ostatnia aktualizacja modelu", "S_PROF_EDIT": "Edytuj", "S_PROF_CLOSE": "Zwiń",
		"S_CONFIRM_DEL": "Usunąć model „%s”? Będzie można pobrać go ponownie.", "S_FREE": "wolne",
		"S_REMOTE_WARN":    "Dźwięk będzie wysyłany na ten serwer. Tryb lokalny jest wyłączony.",
		"S_REMOTE_ASK":     "Dźwięk przestanie być przetwarzany na tym komputerze i będzie wysyłany na %s. Włączyć tryb zdalny?",
		"S_REMOTE_BADGE":   "ZDALNY",
		"S_OK":             "Tak", "S_CANCEL": "Anuluj", "S_DL_START": "Pobierz", "S_DL_CANCEL": "Przerwij pobieranie",
		"S_DL_ASK":    "Model „%s” nie jest pobrany (%s). Zacząć pobieranie?",
		"S_NOT_FOUND": "nic",   "S_AUTHOR_HTML": "<p style=\"font-size:15px;letter-spacing:2px\"><b>Vitalii Yemets</b></p>" +
			"<p>Autor i deweloper {app} — lokalnego narzędzia do dyktowania dla Windows: głos zamienia się w tekst dokładnie tam, gdzie stoi kursor, bez chmury i bez abonamentu.</p>" +
			"<p>Projekt jest otwarty: kod, budowanie i najnowsze wydania są na GitHubie.</p>" +
			"<ul>" +
			"<li>Repozytorium: <span class=\"lnk\" onclick=\"appRepoLink()\">github.com/Vitalii-Yemets/holdtotype</span></li>" +
			"<li>Profil autora: <span class=\"lnk\" onclick=\"appAuthorLink()\">github.com/Vitalii-Yemets</span></li>" +
			"</ul>" +
			"<p>Znalazłeś błąd albo masz pomysł — załóż zgłoszenie w repozytorium.</p>",
		"S_HELP_HTML": "<p class=\"wh\" id=\"s-what\">Co to jest</p>" +
			"<p>Mówisz, a słowa pojawiają się tam, gdzie miga kursor. Tak samo jak przy pisaniu na klawiaturze, tylko szybciej.</p>" +
			"<p class=\"hdim\">Wygląda to tak. Klikasz w pole, w którym zwykle piszesz: w e-mailu, na czacie, w wyszukiwarce, w dokumencie. Przytrzymujesz dwa klawisze i mówisz zdanie zwykłym głosem. Puszczasz. Po sekundzie zdanie jest w polu. Nie trzeba się nigdzie przełączać ani niczego kopiować: aplikacja działa w każdym programie i czeka w tle na swoje klawisze.</p>" +
			"<p class=\"hdim\">Wszystko liczy Twój komputer. Głos nie jest zapisywany: żyje kilka sekund w pamięci, zamienia się w tekst i znika. Do internetu aplikacja wychodzi tylko wtedy, gdy pobierasz model, model tłumaczenia albo pakiet językowy, szukasz modelu na Hugging Face i gdy sprawdza, czy wyszła nowa wersja; to sprawdzanie można wyłączyć. Reszta idzie przez sieć tylko wtedy, gdy sam wybrałeś zewnętrzny serwer do rozpoznawania, obróbki końcowej albo tłumaczenia napisów.</p>" +
			"<p class=\"hdim\">Słowo „model” będzie się dalej często pojawiać. To po prostu plik, który umie rozpoznawać mowę. Pobierasz go raz, a potem leży w folderze obok aplikacji; im jest większy, tym dokładniej słyszy i tym wolniej działa. Modele pobiera się, wyładowuje z pamięci i usuwa na karcie „Modele”; na kartach „Języki”, „Obróbka końcowa” i „Napisy i tłumaczenie” wybiera się je tylko spośród zainstalowanych.</p>" +
			"<p class=\"wh\" id=\"s-flow\">Co się dzieje, gdy puścisz klawisze</p>" +
			"<div class=\"hflow\">" +
			"<span>nagrywanie</span><em>→</em><span>rozpoznawanie</span><em>→</em><span>zamiany</span><em>→</em><span>komendy</span><em>→</em><span>tłumaczenie</span><em>→</em><span>edycja</span><em>→</em><span>wstawianie</span>" +
			"</div>" +
			"<p>Zwykle trwa to sekundę lub dwie i nie trzeba znać poszczególnych kroków. Ale jeśli tekst kiedyś wyjdzie inny, niż się spodziewasz, ten łańcuch łatwo pokaże, który krok go zmienił.</p>" +
			"<ul>" +
			"<li><b>Nagrywanie.</b> Dopóki klawisze są wciśnięte, aplikacja słucha mikrofonu. Zbyt krótkie naciśnięcie pomija, żeby przypadkiem trącony klawisz nie zaczynał dyktowania.</li>" +
			"<li><b>Rozpoznawanie.</b> Głos zamienia się w litery. Zajmuje się tym model. Dla rosyjskiego zwykle działa GigaAM, dla polskiego Parakeet, dla większości pozostałych języków Nemotron, a Whisper zajmuje się resztą języków i tłumaczeniem; to tylko nazwy i nie musisz ich wybierać ręcznie.</li>" +
			"<li><b>Zamiany.</b> Twoja osobista lista „usłyszane → poprawne”. Jeśli model uparcie pisze „git hub” zamiast „GitHub”, poprawiasz to raz i od tej pory poprawia się samo.</li>" +
			"<li><b>Komendy.</b> Kilka fraz działa jak przyciski. Powiedz „nowy wiersz”, a tekst przejdzie do nowego wiersza, przy czym same te słowa nie trafią do pola.</li>" +
			"<li><b>Tłumaczenie.</b> Jeśli jest włączone, mówisz w jednym języku, a tekst trafia do pola w innym.</li>" +
			"<li><b>Edycja.</b> Krok opcjonalny. Drugi model porządkuje tekst: usuwa „yyy” i „no wiesz”, stawia przecinki, nadaje sformułowaniom służbowy ton.</li>" +
			"<li><b>Wstawianie.</b> Tekst trafia do pola. To, co przed dyktowaniem było w schowku, wraca na swoje miejsce.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Gdy to wszystko trwa, na dole ekranu widać wąski pasek z nazwą bieżącego kroku. Po nim od razu wiadomo, że aplikacja pracuje, a nie zawiesiła się.</p>" +
			"<p class=\"hdim\">Jeśli modele zostały wyładowane z pamięci — przyciskiem albo po bezczynności — nagrywanie i tak zaczyna się od razu po naciśnięciu, a rozpoznawanie rusza, gdy tylko model się wczyta: pasek pokazuje w tym czasie wczytywanie, a tekst pojawia się kilka sekund później niż zwykle.</p>" +
			"<p class=\"wh\" id=\"s-first\">Pierwsze uruchomienie</p>" +
			"<p>Przy pierwszym starcie aplikacja prowadzi cię przez trzy kroki. To zajmie minutę, a potem możesz dyktować.</p>" +
			"<ul>" +
			"<li><b>W jakim języku będziesz dyktować.</b> Najważniejsze pytanie: na podstawie odpowiedzi aplikacja sama dobierze odpowiedni model i pobierze go w tle, a postęp jest widoczny. Jeśli ten język różni się od języka okna, od razu pojawi się wiersz, w którym możesz zmienić także język interfejsu.</li>" +
			"<li><b>Próba.</b> Skrót klawiszowy (domyślnie Ctrl i klawisz Windows; żeby go zmienić, naciśnij to, co wygodnie trzymać jedną ręką), mikrofon ze wskaźnikiem poziomu na żywo i pole, w którym możesz podyktować zdanie na próbę. Jeśli wskaźnik nie rusza się, gdy mówisz, wybrany jest niewłaściwy mikrofon. Pole ożywa, gdy tylko model jest na miejscu.</li>" +
			"<li><b>Gotowe.</b> Przełącznik „Uruchamiaj z Windows” i kreator jest zakończony.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Każdy krok można pominąć i wrócić do niego później: wszystko to jest w ustawieniach. Model pobiera się dalej w tle, nawet jeśli przejdziesz dalej albo zakończysz kreator, zanim pobieranie się skończy. Jeśli zechcesz przejść kreator jeszcze raz, uruchom aplikację z parametrem <code>-wizard</code>. Po aktualizacji kreator już się nie pojawia.</p>" +
			"<p class=\"wh\" id=\"s-overlay\">Pasek na dole ekranu</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hpill\"><span class=\"hdot\"></span><span>Mów…</span><span class=\"hbars\"><i style=\"height:6px\"></i><i style=\"height:13px\"></i><i style=\"height:9px\"></i><i style=\"height:16px\"></i><i style=\"height:7px\"></i><i style=\"height:12px\"></i></span><span>✕</span></div>" +
			"<div class=\"hcap\">tak aplikacja pokazuje, że cię słyszy</div>" +
			"</div>" +
			"<p>Podczas dyktowania to jedyna rzecz widoczna na ekranie. Pasek jest mały, nie przechwytuje myszy i nie przeszkadza w pracy: po prostu mówi, co się właśnie dzieje z twoim zdaniem.</p>" +
			"<ul>" +
			"<li><b>„Mów…”</b> Trwa nagrywanie. Słupki obok podskakują w rytm głosu. Jeśli leżą nieruchomo, nie słychać cię i nie ma sensu mówić dalej.</li>" +
			"<li><b>„Rozpoznawanie…”</b> Klawisze puszczone, pracuje model. Zwykle sekunda lub dwie. Pierwsze dyktowanie po uruchomieniu trwa dłużej: model jest wtedy wczytywany do pamięci.</li>" +
			"<li><b>„Tłumaczenie…”</b> Trwa tłumaczenie.</li>" +
			"<li><b>„Edycja: Cleanup (1/2)”</b> Tekst poprawia drugi model. Widać, które polecenie jest wykonywane i ile ich jest w sumie.</li>" +
			"<li><b>„Wstawiono: 128 znaków”</b> Gotowe, tekst jest już w polu. Pasek sam zgaśnie po kilku sekundach.</li>" +
			"<li><b>Krzyżyk.</b> Rozmyślisz się? Kliknij go na dowolnym etapie. Nagranie zostaje wyrzucone, do pola nic nie trafi.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Pasek można wyłączyć, ustawić w dowolnym rogu, przypiąć do kursora albo po prostu przeciągnąć myszą tam, gdzie nie przeszkadza. Wszystko to jest na zakładce „Sterowanie i zachowanie”.</p>" +
			"<p class=\"wh\" id=\"s-state\">Ekran „Stan”</p>" +
			"<p>Ten ekran odpowiada na jedno pytanie: czy można teraz dyktować. Jeśli nie, mówi dlaczego i daje przycisk, który prowadzi tam, gdzie to się naprawia. Pierwszy blok to „Podsumowanie”: gotowość do dyktowania, napisy, wersja, pamięć i statystyki. Każde przejście w oknie ustawień — przycisk, strzałka czy plakietka — otwiera właściwą kartę i na kilka sekund podświetla miejsce, do którego prowadzi, tak jak wyszukiwanie w ustawieniach podświetla to, co znalazło.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hcard\"><span class=\"hled\"></span><div class=\"ht\"><b>Gotowe do dyktowania</b><span>przytrzymaj i mów — tekst trafia tam, gdzie stoi kursor</span></div><span class=\"hkey\">ctrl</span><span style=\"color:var(--dim)\">+</span><span class=\"hkey\">win</span></div>" +
			"<div class=\"hcap\">zielony kwadrat oznacza, że aplikacja nasłuchuje swoich klawiszy</div>" +
			"</div>" +
			"<p>Górna karta bywa trzech rodzajów. <b>Zielona</b>: wszystko w porządku, obok przypomnienie o klawiszach. <b>Żółta</b>: aplikację wyłączono przez ikonę w zasobniku obok zegara i klawisze nie działają, dopóki nie naciśniesz „Włącz” bezpośrednio na tej karcie. <b>Czerwona</b>: ustawienia sobie przeczą. Wybrano rozpoznawanie na innym komputerze, ale nie podano adresu. Na czerwonej karcie przycisk „Otwórz ustawienia serwera” prowadzi do wyboru serwera na karcie „System”.</p>" +
			"<p>Niżej jest to, na co zwykle tylko się zerka:</p>" +
			"<ul>" +
			"<li><b>Napisy.</b> Karta tuż pod górną: czy napisy są wyłączone, wczytują model, działają czy uruchamiają się ponownie, z modelem i tym, jak przychodzi tekst, ich skrót, jeśli jest ustawiony, przycisk, który je włącza lub wyłącza, i strzałka do zakładki „Napisy i tłumaczenie”. Pod spodem są przełączniki „Tłumaczenie” i „Zapisuj transkrypcję” oraz trzy małe karty układu, te same co w zakładce „Napisy i tłumaczenie”: w dwóch wierszach, w dwóch kolumnach albo tylko tłumaczenie. Dopóki przełącznik „Zapisuj transkrypcję” jest włączony, to, co słychać, i tłumaczenie trafiają do plików tekstowych. Działa od razu, także w trakcie działania napisów. Przycisk „Włącz ręcznie” uruchamia napisy prosto stąd; jeśli nie mają własnego skrótu, na jego miejscu jest przycisk „Przypisz…”, który go ustawia. Gdy napisy słuchają wybranych programów albo także mikrofonu, wiersz pod tytułem je wymienia — „słuchają Zoom Meetings i mikrofonu” — a gdy żaden z wybranych programów nie odtwarza dźwięku, mówi, na co napisy czekają.</li>" +
			"<li><b>Wersja.</b> Numer wersji i przycisk „Sprawdź”, który sprawdza, czy wyszła nowsza wersja. Jeśli tak, aplikacja powie o tym tutaj.</li>" +
			"<li><b>Pamięć.</b> Ile jej jest wolnej, który model jest w niej teraz i ile wszystkie modele zajmują na dysku. Przycisk „Wyładuj” zwalnia pamięć od razu, na przykład przed wymagającą grą. Następne dyktowanie nie przepada: nagrywanie zaczyna się od razu, model w tym czasie się wczytuje, a tekst pojawia się kilka sekund później.</li>" +
			"<li><b>Statystyki.</b> Karta pod wersją i pamięcią: ile słów i dyktowań dziś i w wybranym okresie, ile czasu zaoszczędził ten okres przy twojej szybkości pisania, a pod liczbami słupki słów z tego okresu. Okres wybiera się przyciskami w nagłówku karty: „Tydzień”, „Miesiąc”, „Kwartał”, „Pół roku”, „Rok”, „Cały czas” i „Własny okres”; to ten sam wybór co na zakładce „Statystyki”, a program go zapamiętuje. „Własny okres” otwiera zakładkę, na której ustawia się daty. Przed pierwszym dyktowaniem jest w niej jedna linijka o tym, co się tu pojawi. Strzałka otwiera zakładkę „Statystyki”.</li>" +
			"<li><b>Szybkie ustawienia.</b> Pięć kart z tym, czego używa się najczęściej: mikrofon, język, pasek, dźwięk, start z Windows. Pokazują, jak wszystko jest teraz ustawione, a strzałka prowadzi na zakładkę, na której się to zmienia. Przełączników celowo tu nie ma, żeby niczego nie przestawić mimochodem.</li>" +
			"<li><b>Modele.</b> Co jest zainstalowane, co działa w tej chwili, za które języki odpowiada i co po prostu leży na dysku.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-system\">Zakładka „System”</p>" +
			"<p>Wygląd aplikacji, jej współpraca z Windows i kilka przycisków serwisowych. Na co dzień zagląda się tu raz w roku.</p>" +
			"<p class=\"hsub\">Jak wygląda aplikacja</p>" +
			"<p>Trzy wiersze: język interfejsu, wygląd i kolor. Na działanie aplikacji nie wpływają wcale.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Język interfejsu</td><td>Język okna ustawień i napisów na pasku. Z językiem dyktowania nie ma nic wspólnego: okno może być po polsku, a dyktować będziesz po angielsku.</td></tr>" +
			"<tr><td>Wygląd</td><td>Ogólny styl. Jest ich siedem: „Edytor” (domyślny: ciemnoszary z niebieskim), „Fluent” (jak Ustawienia w Windows 11), „Studio” (grafit z pomarańczowym, prawie bez zaokrągleń), „Miękki” (jasny liliowy, zaokrąglony), „Dokument” (papier z niebieskim), „Neon” (fiolet z gradientem od różu do turkusu) i „Terminal” (zielone litery na czarnym tle, nawiasy wokół przycisków). Każdy z nich używa tej samej czcionki, IBM Plex Mono. Wybiera się go kartą: każda pokazuje małe okno w tym wyglądzie i jego nazwę, a okno ustawień zmienia się od razu.</td></tr>" +
			"<tr><td>Kolor</td><td>Odcień tylko dla stylu „Terminal”: zielony, bursztynowy, niebieski, różowy. W tym samym kolorze będą pasek i ikona w zasobniku. Pozostałe style mają własne kolory i ten wiersz się chowa.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Uruchamianie i aktualizacje</p>" +
			"<p>Tutaj decydujesz, czy aplikacja startuje razem z systemem i czy śledzi nowe wersje.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Uruchamiaj z Windows</td><td>Aplikacja wystartuje przy logowaniu do systemu i będzie czekać na twoje klawisze. To zwykły wpis w autostarcie, taki sam, jaki można tam dodać samodzielnie.</td></tr>" +
			"<tr><td>Sprawdzaj przy starcie</td><td>Raz, przy starcie, aplikacja pyta, czy wyszła nowsza wersja. Poza pobieraniem modeli nie łączy się z internetem. Wyłącz to, a o nowych wersjach będziesz się dowiadywać na własną rękę.</td></tr>" +
			"<tr><td>Aktualizacje</td><td>Przycisk „Sprawdź aktualizacje” sprawdza od razu. Jeśli jest nowsza wersja, aplikacja pobierze ją i zainstaluje na miejscu starej: ustawienia, modele i historia zostają.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Usługa</p>" +
			"<p>Trzy przyciski na wypadek, gdy coś poszło nie tak.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Dziennik</td><td>Przycisk „Otwórz dziennik” otwiera plik, w którym aplikacja zapisuje, co robiła: który model się uruchomił, ile trwało rozpoznawanie, kiedy modele zostały wyładowane, gdzie wystąpił błąd. Przyczyna jest zwykle opisana słowami, nie kodami. Plik nie rośnie bez końca: stare wpisy ustępują nowym.</td></tr>" +
			"<tr><td>Wczytaj config.json ponownie</td><td>Wszystkie ustawienia są w jednym pliku tekstowym obok aplikacji. Jeśli zmieniasz go ręcznie albo przenosisz z innego komputera, ten przycisk wczyta zmiany bez ponownego uruchamiania.</td></tr>" +
			"<tr><td>Przywróć ustawienia</td><td>Ustawia wszystko tak jak po instalacji. Pobrane modele i historia zostają na miejscu: kasowane są tylko ustawienia.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Serwer rozpoznawania</p>" +
			"<p>Mowę rozpoznaje osobny mały program. Zwykle leży obok aplikacji, uruchamia się sam i nie musisz o nim myśleć. Można go jednak uruchomić na innym komputerze: na przykład na domowym, z mocną kartą graficzną, a dyktować z lekkiego laptopa. Wyboru dokonujesz znacznikiem na karcie.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"srccard on\"><h3 class=\"srchead\"><span class=\"hpick on\"></span>Na tym komputerze</h3><div class=\"sum\"><div class=\"sumrow\"><span class=\"sumk\">wątki CPU</span><span class=\"sumv\">4</span></div><div class=\"sumrow\"><span class=\"sumk\">autostart</span><span class=\"sumv\">włączony</span></div><div class=\"sumrow\"><span class=\"sumk\">port</span><span class=\"sumv\">8910</span></div><div class=\"sumrow\"><span class=\"sumk\">plik</span><span class=\"sumv off\">whisper-server.exe obok aplikacji</span></div></div><div class=\"acts\"><button type=\"button\" class=\"mini\" tabindex=\"-1\">Edytuj</button></div></div>" +
			"<div class=\"hcap\">wybrana karta jest podświetlona</div>" +
			"</div>" +
			"<p>Przycisk „Edytuj” otwiera okno z czterema ustawieniami. Wszystkie mają wartości domyślne i prawie zawsze można ich nie ruszać.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Wątki CPU</td><td>Ile rdzeni procesora oddać rozpoznawaniu. Więcej rdzeni to szybciej, ale tylko do pewnej granicy: dalej nie ma zysku, a inne programy zaczynają zwalniać.</td></tr>" +
			"<tr><td>Uruchamiaj whisper-server automatycznie</td><td>Aplikacja sama uruchamia program rozpoznawania. Wyłączać to warto tylko w jednym przypadku: gdy uruchamiasz go ręcznie i nie chcesz, żeby aplikacja się wtrącała.</td></tr>" +
			"<tr><td>Port</td><td>Numer, pod którym aplikacja rozmawia z programem rozpoznawania wewnątrz twojego własnego komputera. Z zewnątrz nie jest widoczny. Zmieniać go trzeba tylko wtedy, gdy ten numer zajął inny program.</td></tr>" +
			"<tr><td>Ścieżka whisper-server</td><td>Gdzie leży program rozpoznawania. Wypełnia się sama. Własną warto wpisać tylko wtedy, gdy świadomie trzymasz go w innym miejscu: inaczej po przeniesieniu folderu dyktowanie przestanie się uruchamiać.</td></tr>" +
			"</table>" +
			"<p>Druga karta ma jedno ustawienie: adres komputera w sieci, na przykład <code>http://192.168.1.50:8080</code>. Pamiętaj: w tym wariancie nagrany głos trafia na tamtą maszynę, a pod zwykłym adresem idzie nieszyfrowany. W sieci domowej to normalne, ale przez internet lepiej tak nie pracować. Przycisk „Test połączenia” na tej karcie sprawdza, czy tamten komputer odpowiada.</p>" +
			"<div class=\"hbad\">Jeśli wybrano „Na innym komputerze”, ale nie wpisano adresu, a twoim językiem zajmuje się Whisper, dyktowanie nie zadziała. Aplikacja powie o tym czerwoną kartą na ekranie „Stan”, czerwonym znacznikiem przy zakładce „System” i wierszem na dole okna.</div>" +
			"<p class=\"wh\" id=\"s-library\">Zakładka „Modele”</p>" +
			"<p>Tu zebrane są wszystkie modele aplikacji: te, które są już na komputerze, i te, które można pobrać. Na pozostałych zakładkach model wybiera się tylko spośród zainstalowanych.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Zainstalowane modele</td><td>Każdy model to jeden wiersz: nazwa, do czego jest teraz używany, dokładność i szybkość, rozmiar. Model, który siedzi w pamięci, ma plakietkę „w pamięci” i ikonę wyładowania: przy modelu rozpoznawania wyładowuje rozpoznawanie, przy modelu-redaktorze tylko ten model. Krzyżyk usuwa model, ale najpierw aplikacja pyta, a pytanie mówi, co będzie dalej. Model, który nigdzie nie jest używany, po prostu się usuwa. Języki, które obsługiwał model, przechodzą na model „Auto”; jeśli go nie ma na komputerze, pytanie ostrzeże, że dyktowanie w tych językach nie zadziała, dopóki go nie pobierzesz. Jeśli usuwany jest sam model „Auto”, „Auto” przejdzie na inny zainstalowany model, a jeśli innego nie ma, dyktowanie nie zadziała, dopóki nie pobierzesz nowego. Nieużywany model pokazuje plakietkę, która prowadzi tam, gdzie się go włącza.</td></tr>" +
			"<tr><td>Modele do pobrania</td><td>Modele rozpoznawania do dyktowania i napisów, modele tłumaczenia napisów oraz model Horizon Punctuation Small, który znajduje koniec zdania dla „Tłumacz całe zdania”. Model tłumaczenia pokazuje, ile pamięci karty graficznej zajmuje i czy mieści się w Twojej; tego, który się nie mieści, nie da się pobrać. Plakietka „Warunki korzystania” otwiera warunki właśnie tego modelu. Strzałka pobiera model, krzyżyk przerywa pobieranie; pobrany model przechodzi do „Zainstalowane modele”.</td></tr>" +
			"<tr><td>Wyszukiwanie na Hugging Face</td><td>Modele redaktory do obróbki końcowej. Wpisz nazwę i naciśnij Enter albo lupę; krzyżyk czyści wyszukiwanie. Pobrany model pojawi się wśród zainstalowanych, a włącza się go w zakładce „Obróbka końcowa”.</td></tr>" +
			"<tr><td>Własny model</td><td>Jeśli masz własny model rozpoznawania, włóż go do folderu modeli i uruchom aplikację ponownie — pojawi się na listach języków, które rozumie. Przycisk „Otwórz folder” otwiera folder modeli; blok pokazuje też, jakich plików potrzebują Whisper i sherpa-onnx.</td></tr>" +
			"<tr><td>Wyładowuj modele przy bezczynności</td><td>Jeśli przez wybrany czas — 5, 10 lub 30 minut albo godzinę — nie było ani dyktowania, ani napisów, program wyładowuje z pamięci wszystkie wczytane modele: rozpoznawanie i model-redaktor. To samo robi przycisk „Wyładuj” na „Stan”: następne dyktowanie nagrywa się od razu, model w tym czasie się wczytuje, a tekst pojawia się kilka sekund później. Domyślnie modele zostają w pamięci.</td></tr>" +
			"<tr><td>Sprawdź zainstalowane modele</td><td>Porównuje pobrane pliki z wzorcowymi sumami kontrolnymi. Przydaje się, jeśli połączenie zrywało się podczas pobierania; uszkodzony model trzeba usunąć i pobrać ponownie.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-mic\">Zakładka „Mikrofon”</p>" +
			"<p>Ponad połowa nieudanych dyktowań to nie wina modelu ani ustawień, tylko mikrofonu: aplikacja słucha nie tego, co trzeba, albo prawie cię nie słychać. Na tej zakładce jest wszystko, żeby sprawdzić to w pół minuty.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Mikrofon</td><td>Którego urządzenia słuchać. Opcja „Domyślny systemowy” oznacza „to samo, co wybrano w Windows”. To wygodne, jeśli raz pracujesz w słuchawkach, a raz bez nich: aplikacja sama podąża za systemem.</td></tr>" +
			"<tr><td>Odśwież listę</td><td>Przydaje się, gdy zestaw słuchawkowy podłączono już po uruchomieniu aplikacji: lista zostanie wczytana od nowa.</td></tr>" +
			"<tr><td>Poziom wejścia</td><td>Wskaźnik na żywo. Powiedz coś, a słupki powinny wyraźnie się poruszać. Jeśli stoją, mikrofon jest wyciszony w Windows albo wybrano niewłaściwy.</td></tr>" +
			"<tr><td>Sprawdź mikrofon</td><td>Trzy sekundy nagrania i ocena prostymi słowami: czy jest wystarczająco głośno, czy nie ma przesterowania (gdy dźwięk „trzeszczy”, bo mikrofon jest za blisko) i czy w ogóle słychać mowę. Uruchamia ją przycisk „Test”.</td></tr>" +
			"<tr><td>Sygnały dźwiękowe</td><td>Krótki dźwięk na początku i na końcu nagrania. Szczególnie przydatne, jeśli pasek jest wyłączony: wtedy przynajmniej słychać, że nagrywanie ruszyło.</td></tr>" +
			"<tr><td>Dźwięk sygnału</td><td>Jaki dokładnie dźwięk: głos Windows, dzwonek, marimba i kilka innych. Przycisk obok odtwarza wybrany, żeby nie zgadywać po nazwie.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-hist\">Zakładka „Historia”</p>" +
			"<p>Historia to lista tego, co podyktowano. Tylko tekst: głos nie jest zapisywany nigdzie i nigdy. Domyślnie jest wyłączona, i to celowo: do dyktowań często trafiają sprawy osobiste.</p>" +
			"<p>Warto ją włączyć, jeśli choć raz zdarzyła ci się taka sytuacja: tekst wkleił się do niewłaściwego okna i przepadł; trzeba powtórzyć długie zdanie; chcesz znaleźć to, co było dyktowane wczoraj, i wysłać jeszcze raz.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Jak długo przechowywać</label><span class=\"hnum\"><span class=\"hfld\">7</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span><span class=\"hfld\">dni</span></div>" +
			"<div class=\"hrow\"><label>Ile wpisów przechowywać</label><span class=\"hnum\"><span class=\"hfld\">200</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span></div>" +
			"<div class=\"hcap\">okres można podać w minutach, godzinach lub dniach, dowolną liczbą</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Przechowuj historię dyktowań</td><td>Główny wyłącznik. Po wyłączeniu nowe wpisy przestają się pojawiać, a stare są kasowane.</td></tr>" +
			"<tr><td>Jak długo przechowywać</td><td>Po jakim czasie wpis sam zniknie. Można ustawić pięć minut, jeśli historia jest potrzebna tylko na wypadek „wkleiło się nie tam”, a można trzydzieści dni.</td></tr>" +
			"<tr><td>Ile wpisów przechowywać</td><td>Drugi limit, według liczby. Działa razem z pierwszym: co nastąpi wcześniej, to zadziała. Przy „7 dni i nie więcej niż 50” pięćdziesiąty pierwszy wpis wypchnie najstarszy, nawet jeśli tydzień jeszcze nie minął.</td></tr>" +
			"<tr><td>Nigdy nie zapisuj z tych programów</td><td>Lista wyjątków. Wszystko, co dyktujesz do tych okien (bank, menedżer haseł, czat służbowy), nie trafi do historii, a samo dyktowanie działa jak zwykle. Program można wybrać z listy otwartych okien, bez szukania nazwy pliku. Przycisk „Dodaj program” otwiera okno: wpisz nazwę programu, na przykład keepass.exe, albo wybierz go spośród tych, które są teraz otwarte.</td></tr>" +
			"</table>" +
			"<p>Z każdym wpisem można zrobić cztery rzeczy. <b>Kopiuj</b>: tekst trafi do schowka. <b>Wklej</b>: aplikacja poprosi o wskazanie miejsca. Kliknij właściwe pole w dowolnym programie, a tekst trafi właśnie tam. <b>Usuń</b>: usuwa jeden wpis. <b>Szukaj</b>: przeszukuje i tekst, i nazwę programu. Przycisk „Wyczyść” kasuje wszystko naraz, dlatego prosi o potwierdzenie.</p>" +
			"<p class=\"hdim\">Po prawej stronie każdego wpisu jest napisane, kiedy zniknie, na przykład „do 7 wrz”, a w ostatnim dniu ten napis robi się żółty.</p>" +
			"<p class=\"wh\" id=\"s-dict\">Zakładka „Sterowanie i zachowanie”</p>" +
			"<p>Jak uruchamia się dyktowanie i jak tekst trafia do pola. Zagląda się tu, gdy coś działa nie po twojej myśli: klawisze są niewygodne, tekst się nie wstawia, Enter naciska się sam.</p>" +
			"<p class=\"hsub\">Klawisze</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Skrót klawiszowy</td><td>Naciśnij „Zmień…” i przytrzymaj to, co ci wygodne. Aplikacja przechwytuje tę kombinację w całym systemie, więc nie wybieraj zajętej, na przykład Ctrl+C. Najrzadziej zajęte są kombinacje z klawiszem Windows. Język może mieć też własny skrót, przypisywany w zakładce „Języki”.</td></tr>" +
			"<tr><td>Tryb</td><td>W trybie „przytrzymanie” nagrywa, dopóki klawisze są wciśnięte: puszczasz je i zdanie idzie do przetworzenia. W trybie „przełącznik” pierwsze naciśnięcie włącza nagrywanie, a drugie je wyłącza. Drugi tryb jest wygodny przy długich monologach, gdy ręka męczy się od trzymania klawiszy.</td></tr>" +
			"<tr><td>Zatrzymuj po ciszy</td><td>Tylko w trybie „przełącznik”. Gdy już coś powiesz, pauza tak długa jak ustawiona w „Pauza przed zatrzymaniem, ms” sama kończy nagranie, jakbyś znów nacisnął skrót, a pasek pokazuje „Zatrzymano po ciszy”. Przed twoimi pierwszymi słowami nagranie nigdy się nie zatrzyma, więc po naciśnięciu możesz spokojnie zebrać myśli; jeśli nic nie powiesz, i tak zakończy je limit „Maks. nagranie, s”. Gdy włączone jest „Naciśnij Enter po wstawieniu (auto-wysyłka)”, pauza wysyła wiadomość, więc wybierz dłuższą pauzę.</td></tr>" +
			"<tr><td>Min. nagranie, ms</td><td>Jak krótkie naciśnięcie uznać za przypadkowe. Trącisz klawisze na ułamek sekundy, a aplikacja nic nie zrobi, zamiast wstawiać skrawek słowa.</td></tr>" +
			"<tr><td>Maks. nagranie, s</td><td>Zabezpieczenie przed zapomnianym klawiszem: nagranie samo się urwie i nie będzie przez pół godziny nagrywać w próżnię.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Jak wstawiany jest tekst</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Naciśnij Enter po wstawieniu (auto-wysyłka)</td><td>Tekst nie tylko się wstawi, ale od razu zostanie wysłany: wiadomość pójdzie, wyszukiwanie się wykona. W komunikatorze oszczędza to jeden ruch, w e-mailu czy dokumencie prawie na pewno przeszkodzi.</td></tr>" +
			"<tr><td>Przywróć schowek po wstawieniu</td><td>Wstawianie idzie przez schowek, a aplikacja odkłada z powrotem to, co w nim było: obrazek, plik, skopiowany kawałek tekstu. Zostaw włączone, jeśli często coś kopiujesz i nie chcesz tego tracić.</td></tr>" +
			"<tr><td>Wpisywanie znak po znaku</td><td>Zamiast wkleić tekst w jednym kawałku, aplikacja wpisze go tak, jakby ktoś pisał na klawiaturze. To wolniejsze, ale ratuje tam, gdzie wklejanie ze schowka jest zablokowane: w niektórych formularzach bankowych, terminalach, starych programach.</td></tr>" +
			"<tr><td>Opóźnienie przed wstawieniem</td><td>Krótka pauza, zanim tekst zostanie przekazany oknu. Potrzebna rzadko: bywa, że program nie zdąży przyjąć tekstu i początek zdania przepada.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Pasek na ekranie</p>" +
			"<p>Tutaj decydujesz, czy w ogóle go pokazywać i gdzie dokładnie.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Pokazuj pasek</td><td>Wyłącz, jeśli przeszkadza albo wystarczają ci sygnały dźwiękowe.</td></tr>" +
			"<tr><td>Gdzie pokazywać pasek</td><td>Schemat ekranu z dziewięcioma miejscami: kliknij ten róg, w którym pasek nie będzie przeszkadzał.</td></tr>" +
			"<tr><td>Przy kursorze</td><td>Pasek pojawia się obok miejsca, w które dyktujesz. Jeśli program nie podaje, gdzie jest kursor, to obok wskaźnika myszy.</td></tr>" +
			"<tr><td>Własne miejsce</td><td>Pasek można po prostu przeciągnąć myszą, a on zapamięta to miejsce.</td></tr>" +
			"<tr><td>Ekran</td><td>Na którym monitorze go pokazywać, jeśli jest ich kilka.</td></tr>" +
			"<tr><td>Pokazywać rozpoznany tekst</td><td>Po wstawieniu na pasku widać samo zdanie, a nie liczbę znaków. Wygodne do sprawdzania, ale zdanie zobaczy każdy, kto patrzy na twój ekran.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-models\">Zakładka „Języki”</p>" +
			"<p>Tutaj mówisz, w jakim języku będziesz dyktować, a aplikacja decyduje, czym to rozpoznawać. Modeli jest kilka: jedne są szybkie, inne dokładne, jeszcze inne znają rzadkie języki.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Język mowy źródłowej</td><td>Język, w którym mówisz. Jeśli mówisz w kilku, wybierz „Auto”: model sam się zorientuje, choć trochę wolniej i trochę mniej dokładnie, niż gdy język jest podany wprost.</td></tr>" +
			"<tr><td>Który model dla którego języka</td><td>Kliknij język, a rozwinie się lista zainstalowanych modeli, które go znają, z oceną szybkości i dokładności oraz potrzebną pamięcią. Jeśli zalecany model nie jest jeszcze pobrany, stoi na końcu: włącz go, a aplikacja zaproponuje pobranie. Pozostałe modele pobiera się w zakładce „Modele”. Tak jeden język może zachować szybki model, a inny dostać dokładny. Osobny wiersz „Auto” jest wspólny: jego model obsługuje wszystkie języki, którym nie wybrano własnego, i na liście są one szare. Ten sam model rozpoznaje też, w jakim języku mówisz, gdy język mowy źródłowej nie jest ustawiony.</td></tr>" +
			"<tr><td>Własny skrót</td><td>W rozwiniętym języku jest miejsce na jego własną kombinację klawiszy. Przytrzymaj ją, a dyktowanie idzie w tym języku jego modelem, zamianami i regułami, niezależnie od ustawionego języka mowy źródłowej; główny skrót zachowuje język wybrany wyżej. Tak dyktuje się po angielsku jedną kombinacją, a we własnym języku inną, bez otwierania ustawień. Podczas nagrywania pasek pokazuje kod języka. Kombinacja nie może powtarzać głównej ani kombinacji innego języka.</td></tr>" +
			"</table>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Rosyjski<span class=\"hs\">GigaAM v3 · dokładność 5 z 5 · szybkość 5 z 5 · 232 MB</span></label><span class=\"hchip\"><i></i>aktywna</span></div>" +
			"<div class=\"hrow\"><label>Angielski<span class=\"hs\">jak automatyczne wykrywanie · Nemotron 3.5</span></label><button class=\"hbtn\">Dobierz</button></div>" +
			"<div class=\"hcap\">widać, który model obsługuje dany język i ile to kosztuje w szybkości i miejscu na dysku</div>" +
			"</div>" +
			"<p class=\"hsub\">Tłumaczenie</p>" +
			"<p>Niektóre modele potrafią nie tylko spisać mowę, ale od razu ją przetłumaczyć: mówisz w jednym języku, a w polu pojawia się tekst w innym. Tłumaczy Whisper: na angielski własnym wbudowanym zadaniem tłumaczenia, na pozostałe języki dzięki temu, że język wyniku podaje mu się jako język mowy; przy odległych parach językowych jakość bywa nierówna. Jeśli wybrany model nie umie tłumaczyć, obok przełącznika pojawi się pomarańczowy wiersz: przy zainstalowanym Whisperze pasek zaproponuje tłumaczenie za jego pomocą, a w przeciwnym razie tekst zostanie w języku mowy źródłowej.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Zmień język wyjściowego tekstu</td><td>Włącza tłumaczenie.</td></tr>" +
			"<tr><td>Domyślny język wyjściowego tekstu</td><td>Na jaki język tłumaczyć, jeśli nie wybierzesz innego w trakcie dyktowania.</td></tr>" +
			"<tr><td>Pytaj o język wyjściowego tekstu</td><td>Można nie pytać i zawsze tłumaczyć na język domyślny. Można pytać za każdym razem: po dyktowaniu na pasku pojawią się przyciski z językami. Można też pytać z limitem czasu: te same przyciski, ale jeśli nie zdążysz nacisnąć, zostanie użyty język domyślny. Wiersz „Limit, s” to liczba sekund, przez które pasek czeka na wybór, zanim weźmie język domyślny.</td></tr>" +
			"<tr><td>Języki w oknie dialogowym</td><td>Które języki pokazywać jako te przyciski. Zostaw dwa lub trzy, których naprawdę używasz, inaczej wybieranie potrwa dłużej niż mówienie.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-rules\">Zakładka „Reguły”</p>" +
			"<p>Trzy listy, które poprawiają tekst automatycznie, jeszcze zanim trafi do okna. Wszystkie trzy są opcjonalne: bez nich aplikacja świetnie działa.</p>" +
			"<p class=\"hsub\">Znaki i wielkie litery</p>" +
			"<p>Skąd w tekście biorą się kropki, przecinki i wielkie litery. Są trzy warianty: <b>z modelu</b> (model stawia je tak, jak usłyszał; szybko i zwykle wystarcza), <b>od modelu redaktora</b> (znaki dodaje drugi model; staranniej, ale każde dyktowanie wydłuża się o kilka sekund) i <b>usuwać</b> (tekst jednym ciągiem bez znaków; potrzebne rzadko, na przykład do pola wyszukiwania).</p>" +
			"<p class=\"hsub\">Słownik</p>" +
			"<p>Lista słów, których model zwykle nie zna: nazwiska, nazwy firm, terminy branżowe. To nie rozkaz „pisz tak”, tylko podpowiedź: gdy usłyszy coś podobnego, model chętniej wybierze twoją wersję.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hchips\"><span class=\"hchip\">GitHub</span><span class=\"hchip\">Docker</span><span class=\"hchip\">Kubernetes</span><span class=\"hchip\">HoldToType</span></div>" +
			"<div class=\"hcap\">słowa dodaje się po jednym i każde ma własną kartę</div>" +
			"</div>" +
			"<p class=\"hdim\">Słownik czytają tylko modele Whisper. Nemotron, Parakeet, GigaAM i pozostałe modele w ogóle nie przyjmują podpowiedzi: dla nich narzędziem jest lista zamian poniżej. Domyślny zestaw słów zmienia się razem z językiem, dopóki nie wpiszesz własnego.</p>" +
			"<p class=\"hsub\">Zamiany po rozpoznaniu</p>" +
			"<p>To też lista słów, ale działa inaczej: to już nie podpowiedź, tylko gwarancja. To, co pojawi się po lewej, zmieni się w to, co po prawej. Każda zamiana ma trzy przełączniki: <b>Tylko całe słowa</b> (wtedy „kod” nie ruszy „kodowania”, i zwykle o to właśnie chodzi), <b>Uwzględniaj wielkość liter</b> (wtedy „Róża” i „róża” to różne słowa) i <b>Język reguły</b> (zamiana zadziała tylko wtedy, gdy dyktujesz w tym języku).</p>" +
			"<p class=\"hsub\">Komendy głosowe</p>" +
			"<p>Frazy, które nie trafiają do tekstu, tylko wykonują działanie. Złamanie wiersza, nowy akapit i własny tekst są rozpoznawane jako całe słowa w dowolnym miejscu zdania. Anulowanie i komendy formatowania działają tylko na końcu dyktowania, a usuwanie tylko wtedy, gdy powiesz je osobno. Komenda formatowania powiedziana osobno dotyczy następnego dyktowania, a pasek pokazuje „Następna fraza: …”.</p>" +
			"<ul>" +
			"<li><b>„nowy wiersz”</b>: przejść do nowego wiersza;</li>" +
			"<li><b>„nowy akapit”</b>: zostawić pustą linię między akapitami;</li>" +
			"<li><b>„anuluj”</b>: wyrzucić zdanie i niczego nie wstawiać;</li>" +
			"<li><b>„usuń to”</b>: usunąć to, co program wstawił ostatnio;</li>" +
			"<li><b>„jako nagłówek”</b>: postawić przed zdaniem znak, domyślnie #, a po nim pustą linię;</li>" +
			"<li><b>„jako lista”</b>: podzielić zdanie na przecinkach, średnikach i słowie „i” na wiersze zaczynające się od myślnika;</li>" +
			"<li><b>„wielką literą”</b>: zacząć zdanie wielką literą;</li>" +
			"<li><b>„w cudzysłowie”</b>: ująć zdanie w cudzysłów;</li>" +
			"<li><b>„bez kropki”</b>: usunąć kropkę na końcu;</li>" +
			"<li><b>własna komenda</b>: wstawić gotowy fragment, na przykład podpis, adres albo standardową odpowiedź.</li>" +
			"</ul>" +
			"<p>Usuwanie zabiera tylko to, co sam program wstawił ostatnio, i tylko wtedy, gdy od tamtej pory nic nie wpisano ani nie kliknięto, okno jest to samo, tekst nie miał złamań wiersza, nie został wysłany Enterem i minęło najwyżej pięć minut. Tekstu, który już był w oknie, program nigdy nie rusza.</p>" +
			"<p class=\"hdim\">Przycisk „Dodaj słowo” otwiera pole, w które można wpisać od razu kilka słów oddzielonych przecinkami; słowa, które już są w słowniku, są pomijane. „Dodaj zamianę” otwiera okno, w którym wpisuje się, co słychać i co ma wyjść, oraz wybiera trzy przełączniki. „Dodaj komendę” otwiera okno z frazą, akcją z listy i, dla własnej komendy, tekstem, który wstawi.</p>" +
			"<p class=\"wh\" id=\"s-post\">Zakładka „Obróbka końcowa”</p>" +
			"<p>Obróbka końcowa to drugi model, który przepisuje rozpoznany tekst według twojego polecenia. Na przykład: „usuń słowa-wypełniacze i powtórzenia”, „zrób z tego oficjalny e-mail”, „zamień to na listę”. Polecenie pisze się zwykłymi słowami i nazywa się promptem.</p>" +
			"<p>Domyślnie jest wyłączona, i oto dlaczego: to jedyny krok, który wyraźnie spowalnia dyktowanie. Zamiast sekundy czy dwóch wstawianie zajmie kilka sekund, a na słabym komputerze nawet dziesięć.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Włącz przetwarzanie końcowe</td><td>Główny wyłącznik. Dopóki jest wyłączony, reszta zakładki nie działa, a tekst jest wstawiany tak, jak go rozpoznano.</td></tr>" +
			"<tr><td>Model · Lokalny</td><td>Redaktor, który działa na twoim komputerze. Nic nigdzie nie wychodzi, ale potrzebna jest pamięć: takie modele ważą od gigabajta wzwyż. Model wybiera się z listy zainstalowanych; znaleźć i pobrać inny albo usunąć niepotrzebny można w zakładce „Modele”.</td></tr>" +
			"<tr><td>Model · Serwer zewnętrzny</td><td>Zamiast własnego modelu tekst jest wysyłany do zewnętrznej usługi: OpenAI, Groq albo twojego własnego serwera. Szybciej i mądrzej, ale tekst opuszcza komputer. Klucz dostępu jest przechowywany w postaci zaszyfrowanej, a przycisk „Test połączenia” sprawdza, czy adres i klucz działają. Przycisk „Skonfiguruj” otwiera okno z adresem, modelem i kluczem, a „Wyczyść” je usuwa.</td></tr>" +
			"<tr><td>Prompty</td><td>Twoje polecenia dla redaktora. Zaznaczone są stosowane po kolei, z góry na dół: najpierw, powiedzmy, czyszczenie tekstu, potem styl służbowy. Jeśli nic nie jest zaznaczone, obróbka końcowa nic nie robi, a aplikacja ostrzeże o tym żółtym wierszem. Przycisk „Dodaj” otwiera okno, w którym wpisuje się nazwę nowego promptu i jego tekst.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Głos nigdy nie trafia na serwer zewnętrzny, tylko rozpoznany tekst. Ale ten tekst jednak wychodzi, więc włączaj to świadomie.</div>" +
			"<p>Każdy prompt ma <b>nazwę</b> (pod tą nazwą widać go na pasku, gdy działa), <b>treść polecenia</b> zwykłymi słowami, opcjonalny <b>własny skrót klawiszowy</b> (dyktowanie z nim przepuści zdanie tylko przez ten prompt, z pominięciem pozostałych) i <b>test</b>: pole, w którym możesz wpisać zdanie i zobaczyć, co wyjdzie, niczego nie dyktując.</p>" +
			"<p class=\"wh\" id=\"s-subs\">Zakładka „Napisy i tłumaczenie”</p>" +
			"<p>Napisy zapisują to, co odtwarza komputer — rozmowę, film, wykład — i pokazują słowa w małym oknie, które zostaje nad innymi oknami. To samo rozpoznawanie co przy dyktowaniu, tylko dźwięk pochodzi z głośników, a nie z mikrofonu, a dyktowanie działa dalej, gdy napisy są włączone. Własne dźwięki aplikacji nie są zapisywane.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"lays\"><div class=\"srccard lay on\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"188.50\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"91.83\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"2.92\" y=\"38.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"116.50\" y=\"36.50\" width=\"18\" height=\"4\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick on\"></span>w dwóch wierszach</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"107.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"77.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"97.99\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"51.30\" width=\"58.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"130.67\" y=\"19.87\" width=\"92.53\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"30.35\" width=\"108.72\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"40.83\" width=\"69.40\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"51.30\" width=\"83.28\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"126.00\" y=\"15.00\" width=\"1.00\" height=\"42.08\" style=\"fill:var(--line)\"/><rect x=\"124.50\" y=\"28.59\" width=\"4\" height=\"18\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>w dwóch kolumnach</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"30.35\" width=\"174.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"40.83\" width=\"203.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>tylko tłumaczenie</span></div></div>" +
			"<div class=\"hcap\">okno napisów z tłumaczeniem: w dwóch wierszach, w dwóch kolumnach i tylko tłumaczenie</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Włącz napisy</td><td>Włącza je i wyłącza. Wiersz obok mówi, co się dzieje: wyłączone, wczytywanie modelu, nasłuch albo ponowne uruchamianie rozpoznawania. To samo robią menu w zasobniku, własny skrót klawiszowy i krzyżyk na oknie.</td></tr>" +
			"<tr><td>Skrót klawiszowy</td><td>Włącza i wyłącza napisy z każdego okna. Nigdy nie zaczyna dyktowania i nie może powtarzać innego skrótu.</td></tr>" +
			"<tr><td>Czego słuchać</td><td>„Cały dźwięk komputera” — napisy słyszą wszystko, co odtwarza komputer, jak dotąd. „Wybrane programy” — tylko programy, które włączysz na liście „Programy z dźwiękiem”, na przykład rozmowę bez muzyki i powiadomień. Na liście są programy, które mają teraz dźwięk, i wybrane wcześniej, nawet jeśli nie są uruchomione; każdy ma swoją ikonę, stan — „odtwarza dźwięk”, „milczy” albo „nieuruchomiony” — i pasek poziomu: jasny przy włączonych, przygaszony przy tych, które grają, ale napisy ich nie słyszą. Można włączyć kilka programów naraz, a „Odśwież” czyta listę od nowa. Wybiera się cały program, ze wszystkimi jego procesami, więc pojedynczej karty przeglądarki nie da się wydzielić. Program uruchomiony z jednego z wybranych może być słyszalny razem z nim: Windows udostępnia dźwięk programu razem z dźwiękiem programów, które ten uruchomił. Jeśli żaden z włączonych programów nie odtwarza dźwięku, a mikrofon jest wyłączony, napisy czekają i o tym mówią, zamiast samemu przejść na cały dźwięk; programy, które zaczęły lub przestały grać, są podchwytywane bez ponownego uruchomienia. Jeśli Windows nie potrafi udostępnić dźwięku pojedynczego programu, ta karta jest niedostępna, a napisy słuchają całego dźwięku.</td></tr>" +
			"<tr><td>Słyszeć też mój mikrofon</td><td>Dodaje do wybranego dźwięku mikrofon wybrany do dyktowania; samo dyktowanie działa jak zwykle. Twoja mowa trafia tam, gdzie reszta napisów: do okna napisów, do tłumaczenia — także do zewnętrznego serwera tłumaczenia, jeśli to on jest wybrany — i do transkrypcji, jeśli jest zapisywana. Potrzebne są słuchawki, inaczej mikrofon usłyszy rozmówców drugi raz. Jeśli mikrofonu nie da się otworzyć, napisy działają bez niego, a dziennik podaje powód. Dopóki mikrofon jest słyszany, napisy nie czekają na milczące programy: wiersz pod ich tytułem mówi, że słuchają mikrofonu, a wybrane programy na razie milczą.</td></tr>" +
			"<tr><td>Język mowy</td><td>Język tego, czego słuchasz, osobno od języka dyktowania. Model to ten, który zakładka „Języki” daje temu językowi. Model strumieniowy pisze słowa w trakcie mówienia, pozostałe każde zdanie po jego końcu. Model Whisper na procesorze potrzebuje wielu sekund na zdanie, więc jego tekst mocno spóźnia się względem mowy; zaległe zdania trafiają do niego razem i wychodzą jako jeden wiersz. Jeśli model tego języka nie jest zainstalowany albo mocno by się spóźniał, obok pojawia się przycisk „Otwórz „Języki””.</td></tr>" +
			"<tr><td>Tłumaczenie</td><td>Przełącznik w nagłówku włącza tłumaczenie, a „Język tłumaczenia” wybiera język. Z tłumaczeniem okno ma dwie części: u góry bledszym kolorem to, co powiedziano, u dołu tłumaczenie; granicę między nimi można przeciągać myszą, a „Wiersze tekstu” liczą się wtedy dla każdej części. Tytuł okna mówi „Tłumaczenie” i podaje języki, na przykład EN → RU. Mowa jest cięta na frazy na bieżąco i każda fraza od razu idzie do tłumaczenia; tłumacz dostaje razem z nią poprzednie frazy, więc zdanie pocięte na kawałki tłumaczy się spójnie. Fraza, której nie udało się przetłumaczyć, jest pokazywana tak, jak ją usłyszano. Jeśli tłumaczenie jest włączone, ale nie ma czym tłumaczyć, pod nagłówkiem „Tłumaczenie” pojawia się wiersz, który mówi dlaczego — to jedyne miejsce na zakładce, które mówi, że okno pokazuje tekst bez tłumaczenia. Tłumaczenie zapisuje się w osobnym pliku obok transkrypcji. Tłumacza wybiera się w bloku „Tłumacz” poniżej, jedną z trzech kart; program sam go nie zmienia.</td></tr>" +
			"<tr><td>Tłumacz całe zdania</td><td>Tnie mowę do tłumaczenia nie na pauzach, lecz na końcach zdań: mały model interpunkcji na procesorze rozpoznaje po sensie, gdzie kończy się zdanie, a tłumacz dostaje je w całości, więc tłumaczenie przychodzi trochę później. Jeśli zdanie trwa dłużej niż osiem sekund, tłumacz „Dokładny” i serwer zewnętrzny najpierw pokazują szkic tłumaczenia tego, co już padło, a gdy zdanie się skończy, zastępuje go tłumaczenie całego zdania; do transkrypcji trafia tylko ono. Potrzebny jest do tego model Horizon Punctuation Small, 289 MB. Dopóki go nie ma, w wierszu jest napis „Nie ma jeszcze modelu do tego.” i przycisk, który pobiera model, a po pobraniu sam włącza ustawienie; w czasie pobierania widać procenty i krzyżyk, który je przerywa. Model usuwa się w zakładce „Modele”. Bez modelu albo gdy przestanie odpowiadać, mowa jest cięta na pauzach jak wcześniej.</td></tr>" +
			"<tr><td>Dokładny</td><td>Model tłumaczenia na karcie graficznej: tłumaczy najlepiej, fraza po frazie, chwilę po mowie. Temat rozmowy i jej terminy tłumacz ustala sam — na podstawie tego, co już padło — i tłumaczy terminy tak samo przez całą rozmowę. Pod spodem karta pokazuje pobrane modele tłumaczenia jako takie same karty jak modele w zakładce „Języki”: nazwa, paski dokładności i szybkości, ile pamięci karty graficznej potrzeba i ile miejsca model zajmuje na dysku. Tłumaczy ten, którego przełącznik jest włączony; żeby zmienić model, włącz inny. Polecamy Gemma 4 E4B: jest dokładniejszy w terminach. Modelu, który nie mieści się w karcie graficznej albo jeszcze się pobiera, nie da się wybrać: jego karta mówi dlaczego albo pokazuje procent i krzyżyk, który przerywa pobieranie. Własny plik .gguf z folderu models też jest na liście, ale nie jest sprawdzony i tłumaczenie z nim może się nie udać. Inne modele pobiera się i usuwa w zakładce „Modele”; prowadzi tam plakietka pod listą. Jeśli nie ma jeszcze żadnego modelu, karta proponuje pobrać polecany, a jeśli nie zmieści się w Twojej karcie graficznej — zamiast tego mówi dlaczego. Model ładuje się na kartę graficzną, gdy startują napisy, i schodzi z niej, gdy się kończą; jeśli zmienisz model w trakcie napisów, załaduje się nowy, a frazy na niego poczekają.</td></tr>" +
			"<tr><td>Szybki</td><td>Lekki silnik tłumaczenia na procesorze: fraza zajmuje kilka setnych sekundy, a tłumaczenie jest dosłowniejsze niż z modelu. Potrzebuje pakietów językowych po około 35 MB. Wiersz „pakiety językowe” pokazuje dodane pary, na przykład English → Русский; „Dodaj pakiet” otwiera listę par na bieżący język tłumaczenia z rozmiarem tego, co jeszcze trzeba pobrać, a kliknięcie pary zaczyna pobieranie. Pakiety są tylko z angielskim, więc pozostałe pary tłumaczy się w dwóch krokach, przez angielski, i potrzebują obu pakietów; wspólny pakiet pobiera się raz. Krzyżyk przy parze anuluje pobieranie albo, drugim kliknięciem, usuwa parę razem z pakietami, których nie potrzebuje żadna inna para. Gdy język mowy jest wykrywany automatycznie, rozpoznaje się go po pierwszych słowach i tłumaczy się mowę, dla której jest pakiet.</td></tr>" +
			"<tr><td>Serwer zewnętrzny</td><td>Ten sam serwer co na zakładce „Obróbka końcowa”: OpenAI, Groq, własny vLLM — cokolwiek ze zgodnym API. Ustawia się go i sprawdza na tej karcie tak samo jak tam, a zmianę w jednym miejscu widać w drugim; ustawienie go tutaj nie włącza serwera dla obróbki końcowej. Każda skończona fraza napisów trafia na ten serwer; dźwięk nigdy nie wychodzi. Przyciski „Test połączenia”, „Wyczyść” i „Skonfiguruj” działają tak samo jak na karcie „Obróbka końcowa”.</td></tr>" +
			"<tr><td>Okno napisów</td><td>Gdzie stoi, jakie jest duże i jak duże są litery. „Układ” ustawia dwie części okna z tłumaczeniem jedna nad drugą — „w dwóch wierszach” — albo obok siebie, „w dwóch kolumnach”: po lewej to, co słychać, po prawej tłumaczenie; granicę między kolumnami też można przeciągać myszą, a każda kolumna zajmuje całą wysokość okna, więc mieści dwa razy więcej wierszy. Bez tłumaczenia karty niczego nie zmieniają. Trzecia karta, „tylko tłumaczenie”, ukrywa to, co słychać: okno nie dzieli się i pokazuje samo tłumaczenie, a transkrypcja zapisuje się jak dotąd. „Rozmiar tekstu” wybiera się jednym z trzech kafelków z literami; obok widać, który rozmiar jest wybrany. Miejsce wybiera się na obrazku ekranu, tak jak dla paska dyktowania: kliknięcie jednego z dziewięciu miejsc stawia tam okno, a z „Własnym miejscem” może stać gdziekolwiek, gdy przeciągniesz znacznik na obrazku albo samo okno; przy kilku monitorach można wybrać ekran. Rozmiar zmienia się myszą za krawędzie i rogi okna; wysokość staje na całej liczbie wierszy, a szerokość i liczba wierszy są zapamiętywane dla każdej rozdzielczości ekranu. „Wiersze tekstu” obowiązują tam, gdzie rozmiaru jeszcze nie ustalono, a „Przywróć rozmiar” zapomina ustalone. Kółko myszy nad oknem przewija tekst wstecz o trzy wiersze na ząbek; gdy czytasz starszy tekst, nowy go nie przesuwa, a znacznik „do najnowszego ↓” w tytule wraca do bieżącej mowy. Na karcie to wiersze: „Rozmiar okna” — rozmiar i jego przywracanie, „Własne miejsce” — miejsce gdziekolwiek, „Gdzie pokazywać okno” — miejsce na obrazku ekranu, „Ekran” — monitor.</td></tr>" +
			"<tr><td>Zapisuj transkrypcję</td><td>Każde uruchomienie zapisuje plik tekstowy w folderze transcripts obok programu: pierwszy wiersz z datą, językiem i modelem, potem każdy gotowy wiersz z godziną, o której się zaczął. Dopóki pierwszy wiersz nie jest gotowy, nic nie jest zapisywane. Przy włączonym tłumaczeniu nazwa transkrypcji zawiera original i kod języka mowy, a obok pojawia się drugi plik z translation i kodem języka docelowego, na przykład 2026-11-12_10-18-29_original_EN.txt i 2026-11-12_10-18-29_translation_RU.txt. Wiersz „Folder transkrypcji” pokazuje, gdzie leżą, a przycisk „Otwórz folder” otwiera ten folder.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Twoi rozmówcy powinni wiedzieć, że ich słowa są zapisywane.</div>" +
			"<p class=\"wh\" id=\"s-meet\">Zakładka „Podsumowania”</p>" +
			"<p>Spotkanie to rozmowa, którą napisy zapisały do pliku: połączenie, wykład albo film dłuższy niż minuta. Zakładka pokazuje wszystkie, od najnowszych, a wyszukiwanie nad listą szuka nie tylko w podsumowaniach, ale i w samych rozmowach. Kliknij kartę, a spotkanie się otworzy; strzałka po lewej od nazwy, Esc albo kliknięcie „Podsumowania” w menu wracają do listy.</p>" +
			"<p>Każde spotkanie może dostać podsumowanie: co omówiono, co ustalono i co trzeba zrobić. Jego ustawienia są pod listą, w bloku „Podsumowanie”.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Napisz podsumowanie</td><td>Przycisk na karcie spotkania i w jego wnętrzu. Jeśli modelu jeszcze nie ma, aplikacja zapyta, czy go pobrać, i napisze podsumowanie, gdy model będzie gotowy. Kilka spotkań ustawia się w kolejce, a krzyżyk obok postępu zatrzymuje pracę.</td></tr>" +
			"<tr><td>Pisz podsumowanie zaraz po spotkaniu</td><td>Gdy zatrzymasz napisy, podsumowanie pisze się samo, jeśli rozmowa trwała dłużej niż pięć minut. Wyłączone, dopóki tego nie włączysz.</td></tr>" +
			"<tr><td>Język podsumowania</td><td>W jakim języku pisać, niezależnie od tego, w jakim mówiono. Gotowe podsumowania się od tego nie zmieniają.</td></tr>" +
			"<tr><td>W skrócie · Ustalono · Do zrobienia · Otwarte pytania · O czym rozmawiano</td><td>Części podsumowania; pustych nie ma. Po lewej od punktu stoi godzina, o której o tym mówiono: kliknij punkt, a rozmowa otworzy się w tym miejscu.</td></tr>" +
			"<tr><td>Rozmowa</td><td>Cały tekst spotkania z godzinami. Jeśli napisy były tłumaczone, przełącznik pokazuje tłumaczenie albo oryginał. Strzałka obok to „Otwórz plik transkrypcji”.</td></tr>" +
			"<tr><td>Kopiuj</td><td>Kładzie podsumowanie jako tekst do schowka, żeby wkleić je do listu albo czatu.</td></tr>" +
			"<tr><td>Napisz od nowa</td><td>Pisze podsumowanie jeszcze raz i zastępuje poprzednie.</td></tr>" +
			"<tr><td>Usuń spotkanie</td><td>Przenosi transkrypcję, tłumaczenie i podsumowanie do Kosza systemu Windows. Na pendrivie i na dysku sieciowym nie ma Kosza: tam pliki są usuwane na zawsze, a pytanie o tym uprzedza.</td></tr>" +
			"</table>" +
			"<p>Podsumowanie może się mylić: model myli, kto co zaproponował i co ostatecznie ustalono. Dlatego punkty mają godzinę — ważne rzeczy sprawdzaj w rozmowie. Aplikacja nie wie, kto mówi: przy zadaniu stoi osoba tylko wtedy, gdy imię padło na głos.</p>" +
			"<p>Podsumowanie pisze model Gemma 4 E4B na twojej karcie graficznej i potrzebuje 4 GB jej pamięci. Bez takiej karty spotkania i tak się otwierają, dają się przeszukiwać i usuwać, tylko bez podsumowań. Jeśli napisy tłumaczy twój serwer, to on pisze podsumowanie: karta graficzna nie jest potrzebna, ale tekst rozmowy jest do niego wysyłany. Napisy są ważniejsze: dopóki potrzebują karty graficznej, podsumowanie czeka, a rozpoczęte ustępuje miejsca i potem jest pisane od początku.</p>" +
			"<p>Gotowe podsumowanie to plik tekstowy w folderze transcripts obok transkrypcji, ze słowem summary w nazwie.</p>" +
			"<p class=\"wh\" id=\"s-stats\">Zakładka „Statystyki”</p>" +
			"<p>Ile podyktowano i ile czasu to zaoszczędziło. Program przechowuje tylko liczby na dzień: dyktowania, słowa, sekundy mowy, języki, programy, modele i czas napisów; tekstu dyktowań tu nie ma. Statystyki są prowadzone zawsze, także przy wyłączonej historii. Słowa podyktowane do programów z listy „Nigdy nie zapisuj z tych programów” na zakładce „Historia” są liczone, ale trafiają do „Inne”, a nie pod nazwą programu.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Łącznie</td><td>Okres wybiera się przyciskami „Tydzień”, „Miesiąc”, „Kwartał”, „Pół roku” i „Rok” — ostatnie 7, 30, 90, 180 i 365 dni do dziś — oraz „Cały czas” i „Własny okres”; obok widać jego daty. Własny okres dodaje pola „od” i „do”: kliknięcie otwiera kalendarz, można wybrać każdy dzień od pierwszego dnia statystyk do dziś, a jeśli początek wypada po końcu, program je zamienia. Wybór jest wspólny z kartą na zakładce „Stan” i zostaje zapamiętany. Trzy liczby: ile było dyktowań, ile miały słów i ile minut mówiono. „Zaoszczędzone” to czas, jaki zajęłoby wpisanie tych słów, minus czas mówienia, w pełnych minutach; linijka obok pokazuje obie części.</td></tr>" +
			"<tr><td>Gdyby pisać</td><td>Twoja szybkość pisania, od 10 do 150 słów na minutę, domyślnie 40. Zależy od niej tylko „Zaoszczędzone” na tej zakładce i na „Stan”. Jeśli pisanie nie trwa dłużej niż mówienie, oszczędność wynosi 0 i linijka to mówi.</td></tr>" +
			"<tr><td>Według dni</td><td>Słupki słów z okresu: do 31 dni — według dni, do pół roku — według tygodni od poniedziałku do niedzieli, dłużej i dla całego czasu — według miesięcy; tytuł bloku mówi, co pokazują słupki. Bieżący dzień, tydzień lub miesiąc jest wyróżniony. Wskaż słupek, aby zobaczyć daty i liczbę.</td></tr>" +
			"<tr><td>Języki</td><td>W jakich językach dyktowano: udział słów i ich liczba. Gdy język jest rozpoznawany automatycznie, program ustala go na podstawie słów samego dyktowania, a gdy się nie da, pisze „Auto”.</td></tr>" +
			"<tr><td>Programy</td><td>Dokąd trafiał tekst: pięć programów z największym udziałem słów, pod nazwą, którą podaje sam program, na przykład Google Chrome, a reszta jako linijka „Inne”.</td></tr>" +
			"<tr><td>Szybkość</td><td>Ile średnio mija od zwolnienia klawiszy do wstawienia tekstu, osobno dla każdego modelu rozpoznawania, i ile dyktowań rozpoznał.</td></tr>" +
			"<tr><td>Napisy</td><td>Jak długo napisy słuchały dźwięku i ile z tego tłumaczono, a niżej tłumaczenie według par języków. Blok pojawia się, gdy w okresie działały napisy.</td></tr>" +
			"<tr><td>Wyzeruj statystyki</td><td>Usuwa wszystkie liczby ze wszystkich dni. Wcześniej program prosi o potwierdzenie.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\">Przed pierwszym dyktowaniem zakładka pokazuje, co się tu pojawi, i skrót klawiszowy do dyktowania.</p>" +
			"<p class=\"wh\" id=\"s-about\">„O programie” i „Kontakty”</p>" +
			"<p>Na zakładce „O programie” jest krótki opis tego, czym jest aplikacja i jak jest zbudowana, oraz lista wszystkich zewnętrznych bibliotek, z których się składa, wraz z licencjami. Nazwy są klikalne i prowadzą do stron tych projektów. Jest tam też link do repozytorium, w którym leżą kod źródłowy i wszystkie wersje.</p>" +
			"<p>„Kontakty” to trzy karty: e-mail, repozytorium i strona na błędy i pomysły. Każda mówi, do czego służy, i podaje adres, który można zaznaczyć i skopiować. Na dole jest jeden przycisk: „Napisz” otworzy twój program pocztowy z wypełnionym już odbiorcą, „Otwórz” — repozytorium w przeglądarce, „Zgłoś” — stronę błędów i pomysłów. Ikona obok adresu e-mail kopiuje go.</p>" +
			"<p class=\"wh\" id=\"s-files\">Co jest w folderze aplikacji</p>" +
			"<p>Aplikacja jest przenośna: wszystko, co do niej należy, leży w jednym folderze i nie trafia nigdzie indziej.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>config.json</td><td>Wszystkie twoje ustawienia w jednym pliku tekstowym. Można go skopiować na inny komputer, żeby nie konfigurować wszystkiego od nowa.</td></tr>" +
			"<tr><td>holdtotype.log</td><td>Dziennik. Pierwsze miejsce, do którego warto zajrzeć, jeśli aplikacja zachowuje się dziwnie.</td></tr>" +
			"<tr><td>holdtotype-history.json</td><td>Historia dyktowań, jeśli jest włączona. Zwykły tekst: w razie potrzeby plik można po prostu usunąć.</td></tr>" +
			"<tr><td>holdtotype-stats.json</td><td>Statystyki: liczby na dzień, bez tekstu; usuń plik, aby zacząć od nowa.</td></tr>" +
			"<tr><td>models</td><td>Folder z pobranymi modelami, najcięższa część, kilka gigabajtów: modele rozpoznawania, modele-redaktory, model tłumaczenia napisów, a w folderze models/fast pakiety językowe tłumacza „Szybki”. Jego też można przenieść na inny komputer, żeby nie pobierać wszystkiego od nowa.</td></tr>" +
			"<tr><td>transcripts</td><td>Transkrypcje napisów, jeden plik tekstowy na uruchomienie, ich tłumaczenia, gdy tłumaczenie jest włączone, oraz podsumowania spotkań, ze słowem summary w nazwie. To twoje dokumenty: deinstalator usuwa je tylko wtedy, gdy poprosisz także o usunięcie ustawień i danych.</td></tr>" +
			"<tr><td>whisper-server, sherpa-server, llama-server, fast-translator</td><td>Małe programy, które uruchamiają modele: whisper-server i sherpa-server z sherpa-online-server do rozpoznawania, llama-server do modelu-redaktora, llama-server-gpu do modelu tłumaczenia na karcie graficznej, fast-translator do tłumacza „Szybki”. Bez nich model to tylko plik, którego nie ma czym odczytać.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-privacy\">Co trafia do internetu, a co nie</p>" +
			"<ul>" +
			"<li><b>Głos</b> nie jest zapisywany ani wysyłany, chyba że świadomie włączysz rozpoznawanie na innym komputerze.</li>" +
			"<li><b>Napisy</b> są rozpoznawane tutaj, tak samo jak dyktowanie, a transkrypcja zostaje w folderze transcripts; przy rozpoznawaniu na innym komputerze zdania trafiają na ten serwer; przy tłumaczeniu przez serwer zewnętrzny każda gotowa fraza trafia na niego.</li>" +
			"<li><b>Tekst</b> nie opuszcza komputera, chyba że świadomie włączysz zewnętrzny serwer obróbki końcowej.</li>" +
			"<li><b>Historia</b> leży w pliku obok aplikacji i jest czyszczona według ustawionego przez ciebie okresu.</li>" +
			"<li><b>Sieć</b> jest potrzebna, żeby pobrać model, model tłumaczenia albo pakiet językowy, szukać modeli na Hugging Face i sprawdzić aktualizację. Sprawdzanie można wyłączyć.</li>" +
			"<li><b>Klucz</b> do zewnętrznej usługi jest szyfrowany mechanizmami Windows i nigdy nie trafia do dziennika.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-trouble\">Jeśli coś poszło nie tak</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Tekst nie pojawia się w polu</td><td>Program nie przyjmuje wklejania ze schowka. Włącz „Wpisywanie znak po znaku” na zakładce „Sterowanie i zachowanie” albo dodaj krótkie opóźnienie przed wstawieniem.</td></tr>" +
			"<tr><td>Dyktowanie się nie uruchamia</td><td>Skrót klawiszowy jest zajęty przez inny program. Ustaw inny, najlepiej z klawiszem Windows, bo takie są zajęte rzadziej.</td></tr>" +
			"<tr><td>Nagrała się cisza</td><td>Mikrofon jest niewłaściwy albo wyciszony. Otwórz zakładkę „Mikrofon”, spójrz na wskaźnik poziomu i naciśnij „Sprawdź mikrofon”.</td></tr>" +
			"<tr><td>Pierwsze dyktowanie przyszło później niż zwykle</td><td>Model wczytuje się do pamięci przy pierwszym użyciu po uruchomieniu, a także po wyładowaniu — przyciskiem „Wyładuj”, ikoną w wierszu modelu albo ustawieniem „Wyładowuj modele przy bezczynności”. Nagrywanie i tak zaczyna się od razu, a tekst pojawi się, gdy tylko model się wczyta. Jeśli opóźnienie przeszkadza, ustaw „Wyładowuj modele przy bezczynności” na karcie „Modele” na „nie wyładowuj”.</td></tr>" +
			"<tr><td>Model nie jest zainstalowany</td><td>„Stan” i wiersz na dole okna mówią, dla którego języka brakuje modelu. Pobierz go na karcie „Modele” albo wybierz dla tego języka inny zainstalowany model na karcie „Języki”.</td></tr>" +
			"<tr><td>Napisy nie są tłumaczone</td><td>Pod nagłówkiem „Tłumaczenie” na karcie „Napisy i tłumaczenie” jeden wiersz mówi dlaczego: model tłumaczenia albo pakiet językowy nie jest pobrany lub jeszcze się pobiera, zewnętrzny serwer nie jest skonfigurowany albo język tłumaczenia jest językiem mowy. Pobierz brakujące, skonfiguruj serwer albo wybierz innego tłumacza; program sam nigdy go nie zmienia. Pamiętaj, że „Serwer zewnętrzny” wysyła każde rozpoznane zdanie na swój adres.</td></tr>" +
			"<tr><td>Widać napis „Rozpoznawanie niedostępne”</td><td>Wybrano rozpoznawanie na innym komputerze, ale nie podano adresu. Wpisz adres albo wróć do wariantu „Na tym komputerze”.</td></tr>" +
			"<tr><td>Obróbka końcowa niczego nie zmienia</td><td>Nie zaznaczono żadnego promptu, nie wybrano modelu albo serwer zewnętrzny nie odpowiada. Przyczyna jest napisana na samej zakładce, obok wyłącznika.</td></tr>" +
			"<tr><td>Tekst jest dziwny, słowa są zamienione</td><td>Zajrzyj na zakładkę „Reguły”: najpewniej zadziałała zamiana albo komenda głosowa.</td></tr>" +
			"<tr><td>Nic z powyższego</td><td>„System” → „Otwórz dziennik”. Aplikacja zapisuje tam wszystko o sobie, a przyczyna jest zwykle opisana słowami.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\" style=\"margin-top:16px\">Nie ma tu odpowiedzi? Napisz e-mail z zakładki „Kontakty” albo zgłoś problem w repozytorium. Jedno i drugie czyta autor.</p>",
		"S_WIZ_HELLO":      "Dwie minuty na konfigurację",
		"S_WIZ_HELLO_TEXT": "{app} zamienia głos w tekst dokładnie w miejscu kursora: przytrzymaj skrót, powiedz zdanie, puść — tekst jest na miejscu. Wszystko liczy się na twoim komputerze, dźwięk nigdzie nie wychodzi.",
		"S_WIZ_LATER":      "Wszystko, co teraz wybierzemy, można później zmienić w ustawieniach.",
		"S_WIZ_MODEL_TEXT": "Model dla twojego języka zostanie dobrany automatycznie i pobierze się w tle.",
		"S_WIZ_PICKED":     "Dobrany dla języka: %s",
		"S_WIZ_DL_BG":      "Pobiera się w tle, możesz iść dalej",
		"S_WIZ_DL_FAIL":    "Pobieranie zostało przerwane: %s",
		"S_WIZ_RETRY":      "Spróbuj ponownie",
		"S_WIZ_TRY_DL":     "Model wciąż się pobiera (%d%%). Pole zacznie działać, gdy tylko będzie gotowy.",
		"S_WIZ_TRY_LOAD":   "Wczytuję model…",
		"S_WIZ_TRY_LIVE":   "Z modelem %s słowa pojawiają się na pasku, gdy jeszcze mówisz.",
		"S_WIZ_DONE_DL":    "Model wciąż się pobiera. Dyktowanie zacznie działać samo, gdy tylko model będzie na miejscu.",
		"S_WIZ_INPUT_TEXT": "Ten skrót będziesz trzymać podczas mówienia. Powiedz coś i sprawdź, czy pasek poziomu się rusza.",
		"S_WIZ_T_TRY":      "Próba",
		"S_WIZ_TRY_PH":     "tutaj pojawi się tekst",
		"S_WIZ_T_DONE":     "Gotowe",
		"S_WIZ_DONE_TEXT":  "{app} mieszka w zasobniku: lewy klik w ikonę — ustawienia, prawy — menu. Dyktować możesz w każdym oknie, w którym jest kursor tekstu.",
		"S_AUTORUN":        "Uruchamiaj z Windows",
		"S_AUTORUN_SUB":    "Wpis w autostarcie bieżącego użytkownika",
		"S_WIZ_SKIP":       "Pomiń",
		"S_WIZ_BACK":       "Wstecz",
		"S_WIZ_NEXT":       "Dalej",
		"S_WIZ_FINISH":     "Zakończ",
		"S_WIZ_WAIT":       "Czekam na pierwsze zdanie…",
		"S_WIZ_HEARD":      "Usłyszałem:",
		"S_WIZ_HAVE":       "Wszystko, co potrzebne, jest już pobrane",
		"S_WIZ_TRY_TEXT":   "Ustaw kursor w polu poniżej, przytrzymaj %s, powiedz zdanie i puść.",
	}
	msgs["uk"] = map[string]string{
		"menu.sub.start": "Запустити субтитри",
		"menu.sub.stop": "Зупинити субтитри",
		"sub.title": "Субтитри",
		"sub.title.tr": "Переклад",
		"sub.follow": "до останнього ↓",
		"sub.loading": "Завантажую модель…",
		"sub.listening": "Слухаю звук комп'ютера…",
		"sub.listening.apps": "Слухаю вибрані програми…",
		"sub.waiting": "Чекаю на звук від вибраних програм…",
		"sub.restarting": "Розпізнавання перезапускається…",
		"sub.err.nomodel": "Субтитри: для їхньої мови не встановлено модель",
		"sub.err.engine": "Субтитри: рушій розпізнавання не запустився",
		"sub.err.device": "Субтитри: немає пристрою відтворення, який можна слухати",
		"sub.err.lost": "Субтитри зупинено: рушій розпізнавання раз у раз падав",
		"app.name": "{app}", "already.running": "Застосунок уже запущено (іконка в треї).",
		"err.title": "{app} — помилка", "cfg.err.title": "{app} — помилка конфігурації",
		"err.details": "\n\nДеталі у {log}", "err.hook": "Не вдалося встановити хук клавіатури: %s",
		"err.mic": "Мікрофон: %s", "err.hotkey.cfg": "Сполучення клавіш у config.json: %s",
		"err.model.notfound": "Файл моделі не знайдено: %s\nПерезберіть проєкт (.\\build.ps1) або виправте \"model\" у config.json",
		"err.server.repeat":  "whisper-server постійно аварійно завершується — див. {log}",
		"err.server.dead":    "Сервер розпізнавання %s не відповідає (server_url/server_autostart у config.json)",
		"err.server.timeout": "whisper-server не відповів протягом %s",
		"err.server.start":   "whisper-server завершився під час запуску (див. лог)",
		"err.srv.noaddr":    "віддалений сервер розпізнавання не налаштовано — задайте адресу в налаштуваннях",
		"err.webview":        "Для вікна налаштувань потрібен Microsoft WebView2 Runtime (входить до Windows 11).\nЗараз відкриється сторінка завантаження — встановіть його та відкрийте налаштування знову.",
		"status.loading":     "Завантаження моделі…", "status.ready": "Готово — утримуйте %s і говоріть",
		"status.recording": "Йде запис…", "status.transcribing": "Розпізнаю…", "status.disabled": "Вимкнено",
		"status.server.restart": "Сервер розпізнавання впав, перезапускаю…", "status.cfg.err": "Помилка в config.json (див. лог)",
		"status.nomodel": "Модель розпізнавання не завантажена — оберіть її в налаштуваннях",
		"tf.title": "%s не перекладає. Перекласти?",
		"tf.yes": "Так, через %s",
		"tf.no": "Як є",
		"hk.lone": "%s — одиночна клавіша: доки вона призначена, набрати її звичайним способом не вийде",
		"snd.ok": "рівень у нормі",
		"snd.quiet": "тихо — говоріть ближче до мікрофона",
		"snd.clipped": "занадто гучно, звук обрізався",
		"snd.silent": "тиша в записі",
		"status.parked": "Моделі вивантажено — наступне диктування завантажить їх знову",
		"status.nomodel.lang": "Для мови %s не встановлено модель %s — відкрийте «Мови»",
		"menu.settings":  "Налаштування…", "menu.enable": "Увімкнути", "menu.disable": "Вимкнути",
		"menu.open.config": "Відкрити config.json", "menu.open.log": "Відкрити лог",
		"menu.about": "Про застосунок", "menu.quit": "Вихід",
		"menu.lastcopy": "Копіювати останній результат",
		"ov.copied":     "Скопійовано в буфер обміну", "ov.kept": "Скасовано — текст в «Останньому результаті»",
		"ov.llm.skipped": "Вставлено без профілю «%s»",
		"fd.title":       "Фокус змінився — вставити?", "fd.here": "Вставити сюди", "fd.copy": "Копіювати",
		"fd.keep":  "Залишити",
		"err.port.busy": "Порт %d зайнятий іншою програмою. Змініть порт у налаштуваннях.",
		"ov.speak": "Говоріть…", "ov.transcribing": "Розпізнаю", "ov.asking": "Чекаю на відповідь", "ov.inserted": "Вставлено: %d символів", "ov.left": "лишилося %d с", "ov.esc": "1…9 · Enter · Esc — скасувати", "err.net.dns": "Немає зв'язку з %s — перевірте інтернет", "err.net.timeout": "Сервер не відповів вчасно — спробуйте ще раз", "err.net.down": "Не вдалося з'єднатися — перевірте інтернет", "err.net.cert": "З'єднання незахищене — перевірте дату та антивірус", "err.answer": "Сервер відповів незрозуміло — спробуйте пізніше", "err.file.missing": "Файл не знайдено", "err.file.denied": "Немає доступу до файлу — закрийте програму, яка його тримає", "err.disk.full": "На диску немає місця", "err.cancelled": "Скасовано", "err.generic": "Не вийшло — подробиці в журналі", "err.server.launch": "Не вдалося запустити %s — перевірте шлях до сервера в розділі «Система»",
		"ov.err.mic":       "Мікрофон недоступний — перевірте пристрій у налаштуваннях",
		"ov.err.recognize": "Помилка розпізнавання (див. лог)", "ov.err.paste": "Не вставилося — текст у «Останньому результаті»",
		"ov.moved":  "Вікно змінилося — текст у буфері обміну",
		"copy.ok":   "Скопійовано",
		"copy.none": "Нема чого копіювати",
		"copy.fail": "Не вдалося скопіювати: %s",
		"mic.busy":  "Триває диктування, зараз перевірити не можна", "mic.check.ok": "Чути добре: пік %.0f дБ, мовлення на %.0f%% запису",
		"mic.check.quiet": "Надто тихо: пік %.0f дБ — додайте гучності мікрофона у Windows або сядьте ближче", "mic.check.clipped": "Перевантаження: обрізано %.1f%% відліків — зменште гучність мікрофона", "mic.check.silent": "Мовлення не чути — перевірте, чи вибрано той мікрофон і чи не вимкнений він",
		"ov.quiet": "Надто тихо, майже нічого не чути", "ov.clipped": "Перевантаження — звук обрізано",
		"ov.cmd.cancelled": "Скасовано голосом",
		"ov.undo.done": "Стерто: %d символів", "ov.undo.none": "Нічого стирати", "ov.undo.typed": "Не стерто: ви друкували або клацали після вставки",
		"ov.undo.window": "Не стерто: інше вікно", "ov.undo.sent": "Не стерто: текст уже надіслано через Enter", "ov.undo.old": "Не стерто: вставлено надто давно",
		"ov.undo.breaks": "Не стерто: у тексті були перенесення рядків", "ov.undo.long": "Не стерто: текст надто довгий", "ov.undo.moved": "Стирання перервано: вікно змінилося",
		"ov.shape.next": "Наступна фраза: %s", "cmd.heading": "заголовок", "cmd.list": "список", "cmd.capital": "з великої", "cmd.quotes": "в лапках", "cmd.nostop": "без крапки",
		"ov.silence":       "Тиша — нічого не розпізнано", "ov.server.loading": "Сервер ще завантажується",
		"ov.stop.silence":  "Зупинено через тишу",
		"ov.tooshort":  "Занадто коротко — тримайте клавіші довше",
		"ov.cancelled": "Скасовано", "ov.editing": "Редагую: %s", "ov.translating": "Перекладаю",
		"ov.llm.needed": "Ця мова потребує LLM-модуль", "td.title": "Перекласти на:", "td.plain": "Перекласти мовою вихідного мовлення",
		"cap.title": "{app} — сполучення клавіш", "cap.prompt": "Натисніть нове сполучення клавіш\n\nзараз: %s   ·   Esc — скасувати",
		"cap.selected": "Обрано: %s", "cap.cancelled": "Скасовано", "hk.taken": "Сполучення %s зайняте Windows: %s. Диктування може не початися", "hk.lock": "блокування комп’ютера", "hk.desktop": "показати робочий стіл", "hk.explorer": "провідник", "hk.run": "вікно «Виконати»", "hk.settings": "параметри Windows", "hk.search": "пошук", "hk.center": "центр сповіщень", "hk.menu": "меню досвідченого користувача", "hk.clipboard": "журнал буфера обміну", "hk.gamebar": "ігрова панель", "hk.voice": "голосове введення Windows", "hk.project": "проєціювання на екран", "hk.tasks": "подання завдань", "hk.layout": "зміна розкладки", "hk.newdesktop": "новий робочий стіл", "hk.closedesktop": "закрити робочий стіл", "hk.snip": "знімок екрана", "hk.switch": "перемикання вікон", "hk.close": "закрити вікно", "hk.cycle": "перебір вікон", "hk.start": "меню «Пуск»", "hk.taskmgr": "диспетчер завдань", "hk.secure": "екран безпеки",
		"err.hotkey.dup":    "Сполучення «%s» призначено двічі — хоткеї не повинні збігатися",
		"cfg.err.recovered": "config.json пошкоджено (%s).\nФайл збережено як %s, налаштування скинуто до типових.",
		"err.disk.space":    "мало місця на диску: вільно %d МБ, потрібно ~%d МБ",
		"err.model.dir":    "не вдалося створити теку %s — перевірте доступ до неї",
		"err.save":          "не вдалося зберегти налаштування: %s — лишив попередні",
		"err.port":          "порт %d не підходить: потрібен номер від 1024 до 65535",
		"err.nolangs":       "залиште хоча б одну мову в списку для питання про переклад",
		"ov.mic.lost":       "Мікрофон відключено — запис перервано",
		"err.hash":          "завантажений файл пошкоджено — спробуйте ще раз",
		"models.check.ok":   "Перевірено моделей: %d — усі файли цілі",
		"models.check.none": "Немає що перевіряти — жодна встановлена модель не має еталонного хешу",
		"models.check.bad":  "Пошкоджені файли: %s — завантажте модель ще раз",
		"hist.insert.gone":  "запис не знайдено",
		"ov.aim": "Клацніть поле, куди вставити · Esc — скасувати",
		"hist.aim.armed": "клацніть поле, куди вставити",
		"hist.aim.busy": "вже чекаю на клацання",
		"hist.aim.off": "вставку скасовано",
		"hist.insert.nowin": "нікуди вставляти — текст скопійовано в буфер",
		"hist.insert.ok":    "вставлено в «%s»",
		"lists.bad":         "файл не підходить",
		"lists.saved":       "збережено в %s",
		"lists.added":       "додано: %d, пропущено: %d",
		"lists.save.title":  "Куди зберегти списки",
		"lists.open.title":  "Звідки завантажити списки",
		"un.title":          "{app} — видалення", "un.confirm": "Видалити {app} з цього комп'ютера?",
		"un.data": "Видалити також налаштування, завантажені моделі та розшифровки субтитрів?", "un.done": "{app} видалено.",
		"model.switching": "Перемикаю модель — розпізнавач перезапускається…", "model.del.active": "Не можна видалити активну модель",
		"model.del.ok":       "Модель видалено",
		"pack.del.ok": "Мовний пакет видалено",
		"pack.kept": "Пару прибрано зі списку, а її пакет лишився: він потрібен іншій парі",
		"about.text":         "{app} %s\n\nГолос → текст у позицію курсора.\nПоставте курсор у поле введення, утримуйте %s, скажіть фразу, відпустіть — текст вставиться сам.\n\nРозпізнавання: whisper.cpp, повністю локально й офлайн.\nМодель: %s (мова: %s)\n\nНалаштування: клік по іконці в треї або config.json.\nЛоги: {log} (макс. ~2 МБ).",
		"ov.notranslate":     "Активна модель не перекладає — вставлено як розпізнано",
		"ov.engine.fallback": "Другий рушій не запустився — лишаємось на поточному",
		"route.speech":       "Мовлення %s", "route.other": "Інші мови", "route.translate": "Переклад",
		"route.lang.auto":    "будь-яка мова",
		"route.why.language": "тут точніше, з розділовими", "route.why.otherlang": "99 мов",
		"route.why.translate": "перекладає лише Whisper", "route.why.notinstalled": "російську модель не встановлено",
		"route.why.unknownlang": "мову не задано — розпізнає лише Whisper", "route.why.forced": "примусово в config.json",
		"status.line": "Готово · %s · %.1f ГБ вільно", "state.ram.free": "%d МБ вільно",
		"ago.now": "щойно", "ago.min": "%d хв тому", "ago.hour": "%d год тому",
		"chars": "%d символів", "inserted.into": "вставлено в %s",
		"punct.prompt":         "Додай розділові знаки та великі літери. Не змінюй слова, не перекладай, нічого не додавай. Поверни лише виправлений текст.",
		"err.sherpa.notfound":  "розпізнавач sherpa не знайдено: %s",
		"err.sherpa.start":     "sherpa-server завершився під час запуску (див. журнал)",
		"err.sherpa.translate": "ця модель не вміє перекладати",
		"err.sherpa.model":     "Файл моделі не знайдено: %s — завантажте його в налаштуваннях або виправте sherpa_model у config.json",
		"srv.restarting":       "Перезапускаю розпізнавач із новими налаштуваннями…",
	}
	settingsStrings["uk"] = map[string]string{
		"S_SUBS_ON": "Субтитри йдуть",
		"S_SUBS_HERO_HINT": "запустіть — дзвінок чи відео стануть текстом на екрані",
		"S_SUBS_HERO_START": "Запустити вручну",
		"S_SUBS_HERO_STOP": "Зупинити",
		"S_UPDATED_TO": "Програму оновлено до версії %s",
		"S_SUBS_HERO_LIVE": "%s · слова під час мовлення",
		"S_SUBS_HERO_PHRASES": "%s · текст після кожної фрази",
		"S_NAV_SUBS": "Субтитри й переклад",
		"S_SUBS_HINT": "Застосунок записує те, що звучить на комп'ютері, — дзвінок, відео — і показує слова у вікні поверх інших.",
		"S_SUBS_NOTICE": "Співрозмовники мають знати, що їхнє мовлення записується текстом.",
		"S_SUBS_START": "Запустити субтитри",
		"S_SUBS_STOP": "Зупинити субтитри",
		"S_SUBS_OFF": "Субтитри вимкнено",
		"S_SUBS_LOADING": "Завантажую %s…",
		"S_SUBS_LISTEN_LIVE": "Слухаю звук комп'ютера · %s, слова під час мовлення",
		"S_SUBS_LISTEN_PHRASES": "Слухаю звук комп'ютера · %s, текст після кожної фрази",
		"S_SUBS_RESTARTING": "Розпізнавання перезапускається…",
		"S_SUBS_LANG": "Мова мовлення",
		"S_SUBS_LANG_SUB": "Мова того, що ви слухаєте, окремо від мови диктування",
		"S_SUBS_M_LIVE": "Писатиме %s: слова з'являються під час мовлення.",
		"S_SUBS_M_PHRASES": "Писатиме %s: текст з'являється після того, як закінчиться кожна фраза.",
		"S_SUBS_M_ABSENT": "Для цієї мови вибрано модель %s, але її не встановлено.",
		"S_SUBS_M_WHISPER": "%s — модель Whisper: на процесорі їй потрібно багато секунд на кожну фразу, і текст сильно відставатиме від мовлення. Для субтитрів краще підходить потокова або швидка модель.",
		"S_SUBS_GO_MODELS": "Відкрити «Мови»",
		"S_SUBS_REMOTE": "Розпізнавання йде на іншому комп'ютері: кожна фраза надсилається на цей сервер.",
		"S_SUBS_TR": "Переклад",
		"S_SUBS_TR_ONLY_SUB": "почуте приховано, вікно не ділиться на частини",
		"S_SUBS_FPK_ABSENT": "Не завантажено",
		"S_SUBS_TR_LANG": "Мова перекладу",
		"S_SUBS_SENT": "Перекладати цілими реченнями",
		"S_SUBS_SENT_SUB": "модель за змістом знаходить кінець речення, і воно перекладається цілим; переклад надходить трохи пізніше",
		"S_SUBS_SENT_NONE": "Моделі для цього ще немає.",
		"S_PUNCT_FOR": "для субтитрів: знаходить кінець речення",
		"S_PUNCT_USED": "використовується для субтитрів: знаходить кінець речення",
		"S_PUNCT_TIP": "модель пунктуації на процесорі: за змістом знаходить, де закінчилося речення, у 89 мовах",
		"S_PUNCT_DEL_USED": "Модель «%s» зараз %s. Видалити її? Переклад субтитрів знову йтиме за паузами в мовленні.",
		"S_SUBS_TR_MISS_MODEL_GET": "Обрано «Якісний», але модель перекладу ще завантажується, тому поки що текст показується так, як його почуто.",
		"S_SUBS_TR_MISS_PACK_GET": "Обрано «Швидкий», але мовний пакет %s ще завантажується, тому поки що текст показується так, як його почуто.",
		"S_SUBS_TR_MISS_PACKS": "Обрано «Швидкий», але для цієї мови перекладу немає жодного мовного пакета, тому текст показується так, як його почуто.",
		"S_SUBS_TR_MISS_PACKS_GET": "Обрано «Швидкий», але мовний пакет ще завантажується, тому поки що текст показується так, як його почуто.",
		"S_SUBS_Q_HINT": "модель на відеокарті: переклад іде фраза за фразою, за мить після мовлення",
		"S_SUBS_F_HINT": "легкий рушій, працює без відеокарти: перекладає фразу за соті частки секунди, дослівніше за модель",
		"S_SUBS_F_USED": "зайнято",
		"S_SUBS_F_NONE": "немає",
		"S_SUBS_F_GETTING": "завантажується… %s %",
		"S_SUBS_F_AUTO": "Мова мовлення визначається за першими словами; перекладається мовлення, для якого є пакет.",
		"S_SUBS_F_TWO": "%s перекладається у два кроки: спочатку англійською, потім %s.",
		"S_SUBS_F_TO_DE": "німецькою",
		"S_SUBS_F_TO_ES": "іспанською",
		"S_SUBS_F_TO_FR": "французькою",
		"S_SUBS_F_TO_IT": "італійською",
		"S_SUBS_F_TO_PL": "польською",
		"S_SUBS_F_TO_UK": "українською",
		"S_SUBS_F_TO_RU": "російською",
		"S_SUBS_F_ADD": "Додати пакет",
		"S_SUBS_ADD_TITLE": "Додати мовний пакет",
		"S_SUBS_ADD_HAVE": "уже завантажено",
		"S_SUBS_ADD_HINT": "Пакети в легкого рушія є лише з англійською. Інші пари перекладаються у два кроки — спочатку англійською, потім з неї, — і для них потрібні обидва пакети.",
		"S_SUBS_PACK_DLG": "Завантаження мовного пакета",
		"S_SUBS_PACK_ASK": "Мовний пакет «%s» не завантажено (%s). Почати завантаження?",
		"S_SUBS_API_HINT": "Субтитри перекладає зовнішній сервер: OpenAI, Groq, власний vLLM — будь-що із сумісним API. Це той самий сервер, що й у постобробки: якщо змінити його тут, він зміниться і там.",
		"S_SUBS_API_NONE": "не налаштований",
		"S_SUBS_API_WARN": "⚠ Розпізнаний текст субтитрів ітиме на цю адресу. Звук не виходить ніколи. Ключ зберігається зашифрованим.",
		"S_SUBS_API_CLEAR_MORE": "Субтитри залишаться без перекладу, доки ви не оберете іншого перекладача.",
		"S_SUBS_ROWS_SUB": "з увімкненим перекладом — у кожній частині вікна",
		"S_SUBS_ROWS_SUB_COLS": "з перекладом у дві колонки — удвічі більше: рядки там удвічі коротші",
		"S_SUBS_LAYOUT": "Розташування",
		"S_SUBS_LAYOUT_ROWS": "у два рядки",
		"S_SUBS_LAYOUT_COLS": "у дві колонки",
		"S_SUBS_LAYOUT_ONLY": "лише переклад",
		"S_SUBS_ROWS_SUB_ONLY": "вікно не ділиться: стільки рядків у всьому вікні",
		"S_SUBS_LAYOUT_TIP": "межу між частинами можна тягнути мишею",
		"S_SUBS_TR_SAME": "Мова перекладу збігається з мовою мовлення: перекладати нічого.",
		"S_SUBS_WHO_QUALITY": "Якісний",
		"S_SUBS_WHO_TITLE": "Перекладач",
		"S_LISTEN_TITLE": "Що слухати",
		"S_LISTEN_LEAD": "Субтитри слухають увесь звук комп'ютера або лише вибрані програми — наприклад, тільки дзвінок, без музики й сповіщень.",
		"S_LISTEN_ALL": "Увесь звук комп'ютера",
		"S_LISTEN_ALL_HINT": "усе, що відтворює комп'ютер: дзвінки, відео, музика, сповіщення",
		"S_LISTEN_APPS": "Вибрані програми",
		"S_LISTEN_APPS_HINT": "лише те, що відтворюють програми, які ви ввімкнете нижче",
		"S_LISTEN_HEAD": "Програми зі звуком",
		"S_LISTEN_REFRESH": "Оновити",
		"S_LISTEN_PLAY": "відтворює звук",
		"S_LISTEN_QUIET": "мовчить",
		"S_LISTEN_GONE": "не запущена",
		"S_LISTEN_WHOLE": "Програма вибирається цілком: вкладки браузера не розділити.",
		"S_LISTEN_EMPTY": "Зараз жодна програма не відтворює звук. Увімкніть звук у потрібній програмі й натисніть «Оновити».",
		"S_LISTEN_WAIT": "Субтитри почнуть слухати, щойно хоча б одна з вибраних програм відтворить звук.",
		"S_LISTEN_NONE": "Увімкніть хоча б одну програму — інакше субтитрам нічого слухати.",
		"S_LISTEN_CANT": "Windows на цьому комп'ютері не віддає звук окремої програми. Субтитри слухають увесь звук.",
		"S_LISTEN_MIC": "Чути й мій мікрофон",
		"S_LISTEN_MIC_SUB": "ваш голос теж потрапить у субтитри й переклад; потрібні навушники, інакше мікрофон почує співрозмовників удруге",
		"S_LISTEN_ON": "слухають %s",
		"S_LISTEN_ON_ALL": "слухають увесь звук комп'ютера й мікрофон",
		"S_LISTEN_OFF": "запустіть — мовлення з %s стане текстом на екрані",
		"S_LISTEN_OFF_ALL": "запустіть — звук комп'ютера й мікрофон стануть текстом на екрані",
		"S_LISTEN_OFF_NONE": "увімкніть програми на вкладці «%s» — субтитри слухатимуть лише їх",
		"S_LISTEN_WAIT1": "чекають на %s: програма поки не відтворює звук",
		"S_LISTEN_WAITN": "чекають на %s: жодна поки не відтворює звук",
		"S_LISTEN_WAIT0": "чекають: увімкніть хоча б одну програму на вкладці «%s»",
		"S_LISTEN_STATE1": "Субтитри чекають на %s: програма поки не відтворює звук",
		"S_LISTEN_STATEN": "Субтитри чекають на %s: жодна поки не відтворює звук",
		"S_LISTEN_STATE0": "Субтитри чекають: увімкніть хоча б одну програму нижче",
		"S_LISTEN_AND": " і ",
		"S_LISTEN_SEP": ", ",
		"S_LISTEN_MORE_ON": "one:ще %d програму|few:ще %d програми|many:ще %d програм|other:ще %d програми",
		"S_LISTEN_MORE_OFF": "one:ще %d програми|few:ще %d програм|many:ще %d програм|other:ще %d програми",
		"S_LISTEN_MORE_WAIT": "one:ще %d програму|few:ще %d програми|many:ще %d програм|other:ще %d програми",
		"S_LISTEN_MIC_ON": "мікрофон",
		"S_LISTEN_MIC_OFF": "мікрофона",
		"S_LISTEN_MICQ1": "слухають мікрофон; %s поки не відтворює звук",
		"S_LISTEN_MICQN": "слухають мікрофон; вибрані програми поки не відтворюють звук",
		"S_LISTEN_MICQ0": "слухають мікрофон; програми не вибрано",
		"S_SUBS_WHO_SERVER": "Зовнішній сервер",
		"S_SUBS_TRM_CHECKING": "Перевіряється файл…",
		"S_SUBS_TRM_READY": "Готова",
		"S_SUBS_TRM_RUNNING": "Готова, завантажена на відеокарту",
		"S_SUBS_TRM_BAD": "Файл у теці models пошкоджений або неповний",
		"S_SUBS_TRM_ERR": "Не завантажена: %s",
		"S_SUBS_TRM_SMALL": "На цьому комп'ютері вона не запрацює: потрібна відеокарта від %s ГБ власної пам'яті, у вашої %s ГБ.",
		"S_SUBS_TRM_INTEGRATED": "На цьому комп'ютері вона не запрацює: тут лише вбудована графіка, яка ділить пам'ять із комп'ютером.",
		"S_SUBS_TRM_NOCARD": "На цьому комп'ютері вона не запрацює: Windows не повідомляє про жодну відеокарту.",
		"S_SUBS_TRM_UNKNOWN": "На цьому комп'ютері вона не запрацює: ця версія Windows не описує свою відеокарту.",
		"S_SUBS_TRM_DOWN": "Не запустилася: %s",
		"S_SUBS_TRM_DEL_SURE": "Видалити?",
		"S_SUBS_TRM_W_VULKAN": "драйвер відеокарти не підтримує Vulkan",
		"S_SUBS_TRM_W_DEVICE": "рушій не бачить цю відеокарту",
		"S_SUBS_TRM_W_MEMORY": "на відеокарті бракує вільної пам'яті",
		"S_SUBS_TRM_W_CRASH": "рушій зупинився під час завантаження",
		"S_SUBS_TRM_W_TIMEOUT": "рушій не відповів вчасно",
		"S_SUBS_TRM_W_PORT": "його порт зайнятий іншою програмою",
		"S_SUBS_TRM_W_EXE": "поруч із програмою немає llama-server-gpu.exe",
		"S_NAV_MEET": "Підсумки",
		"S_MEET_HINT": "розмов, довших за хвилину, які субтитри зберегли у файл",
		"S_MEET_FIND": "Знайти в підсумках…",
		"S_MEET_EMPTY": "Тут з'являться розмови, які субтитри збережуть у файл.",
		"S_MEET_SUM": "Підсумок",
		"S_MEET_AUTO": "Робити підсумок одразу після зустрічі",
		"S_MEET_AUTO_SUB": "коли ви зупините субтитри, якщо розмова тривала понад п'ять хвилин",
		"S_MEET_LANG": "Мова підсумку",
		"S_MEET_WHO": "Підсумок пише %s, та сама модель, що перекладає субтитри. Розмова залишається на цьому комп'ютері.",
		"S_MEET_WHO_ONLY": "Підсумок пише %s. Розмова залишається на цьому комп'ютері.",
		"S_MEET_WHO_SERVER": "Підсумок пише ваш сервер, той самий, що перекладає субтитри. Текст розмови надсилається на нього.",
		"S_MEET_NEED": "Для підсумку потрібна модель %s, %s.",
		"S_MEET_GETTING": "Завантажується %s · %s",
		"S_MEET_NOCARD": "Для підсумку потрібна відеокарта з 4 ГБ пам'яті, а на цьому комп'ютері такої немає.",
		"S_MEET_NOSAVE": "Розшифровка не зберігається, нових зустрічей тут не буде.",
		"S_MEET_SAVE_ON": "Увімкнути збереження",
		"S_MEET_MAKE": "Зробити підсумок",
		"S_MEET_RETRY": "Спробувати ще раз",
		"S_MEET_REDO": "Зробити заново",
		"S_MEET_DEL": "Видалити зустріч",
		"S_MEET_BACK": "Усі підсумки",
		"S_MEET_STOP": "Зупинити",
		"S_MEET_FILE": "Відкрити файл розшифровки",
		"S_MEET_PLACE": "Показати це місце розмови",
		"S_MEET_ST_QUEUE": "чекає черги…",
		"S_MEET_ST_SUBS": "чекає кінця субтитрів…",
		"S_MEET_ST_MODEL": "чекає на модель…",
		"S_MEET_ST_LOAD": "завантажує модель…",
		"S_MEET_ST_READ": "читає розмову…",
		"S_MEET_ST_WRITE": "пише підсумок…",
		"S_MEET_ST_READ_N": "читає розмову, частина %s із %s…",
		"S_MEET_ST_WRITE_N": "пише підсумок, частина %s із %s…",
		"S_MEET_BRIEF": "Коротко",
		"S_MEET_DECIDED": "Вирішили",
		"S_MEET_TODO": "Зробити",
		"S_MEET_OPEN": "Питання без відповіді",
		"S_MEET_TOPICS": "Про що говорили",
		"S_MEET_N_DECIDED": "вирішили %s",
		"S_MEET_N_TODO": "зробити %s",
		"S_MEET_N_OPEN": "питання %s",
		"S_MEET_TALK": "Розмова",
		"S_MEET_TR": "переклад",
		"S_MEET_ORIG": "оригінал",
		"S_MEET_NONE": "Підсумку ще немає",
		"S_MEET_DEL_ASK": "Видалити зустріч «%s»? Розшифровка й усе, що її стосується, підуть у кошик Windows.",
		"S_MEET_DEL_GONE": "Видалити зустріч «%s»? Розшифровку й усе, що її стосується, буде видалено назавжди: на цьому диску немає кошика.",
		"S_MEET_DEL_TITLE": "Видалення зустрічі",
		"S_MEET_BUSY": "Цю зустріч зараз не можна видалити: її підсумок ще пишеться.",
		"S_MEET_ERR": "Підсумок не вийшов: %s.",
		"S_MEET_W_EMPTY": "модель повернула порожню відповідь",
		"S_MEET_W_FILE": "файл не записався",
		"S_MEET_W_WINDOW": "вікно моделі на вашому сервері замале для цієї розмови",
		"S_MEET_W_NOSERVER": "сервер не відповів",
		"S_MEET_W_SERVER": "сервер відповів помилкою (%s)",
		"S_SUBS_TRM_DL": "Завантажити",
		"S_SUBS_TRM_CANCEL": "Скасувати",
		"S_SUBS_TRM_DEL": "Видалити",
		"S_SUBS_TRM_TERMS": "Умови використання моделі",
		"S_SUBS_Q_AUTO": "Тему розмови та її терміни перекладач визначає сам — за тим, що вже прозвучало.",
		"S_TRM_F_G4": "точніша з термінами",
		"S_TRM_F_G3": "попередня модель",
		"S_TRM_F_TG": "найплавніший текст; тему розмови не враховує",
		"S_TRM_F_EU": "європейські мови; потрібна відеокарта від 8 ГБ",
		"S_TRM_OWN_TIP": "файл %s з теки models",
		"S_TRM_OWN_WARN": "не перевірена: переклад може не вийти",
		"S_TRM_NOFIT": "не вміщується: потрібна відеокарта від %s ГБ, у вашої %s ГБ",
		"S_TRM_VRAM": "пам'ять відеокарти: %s ГБ",
		"S_TRM_NOTOPIC": "тему розмови не враховує",
		"S_TRM_DISK": "%s на диску",
		"S_TRM_NONE": "Моделі перекладу ще немає.",
		"S_TRM_GET": "Завантажити %s · %s",
		"S_TRM_LIB_TIP": "модель перекладу на відеокарті: %s",
		"S_TRM_LIB_FOR": "для перекладу субтитрів: %s",
		"S_TRM_REC": "рекомендуємо",
		"S_TRM_FITS": "вміщується у вашу відеокарту",
		"S_SUBS_TR_MISS_CARD": "Обрано «Якісний», але відеокарта цього комп'ютера не підходить, тому текст показується так, як його почуто.",
		"S_SUBS_TR_MISS_MODEL": "Обрано «Якісний», але модель перекладу не завантажена, тому текст показується так, як його почуто.",
		"S_SUBS_TR_MISS_START": "Обрано «Якісний», але модель перекладу не запустилася на відеокарті, тому до наступного запуску субтитрів текст показується так, як його почуто.",
		"S_SUBS_TR_MISS_SERVER": "Обрано «Зовнішній сервер», але його не налаштовано, тому текст показується так, як його почуто.",
		"S_SUBS_WHO_FAST": "Швидкий",
		"S_SUBS_FPK": "мовні пакети",
		"S_SUBS_FPK_CHECKING": "Перевіряються файли…",
		"S_SUBS_FPK_BAD": "Файл пакета пошкоджений або неповний",
		"S_SUBS_FPK_ERR": "Не завантажено: %s",
		"S_SUBS_FPK_EXE": "поруч із програмою немає fast-translator.exe",
		"S_SUBS_TR_MISS_PACK": "Обрано «Швидкий», але мовний пакет %s не завантажено, тому текст показується так, як його почуто.",
		"S_SUBS_TR_MISS_LANG": "Обрано «Швидкий», але мову мовлення не вдалося визначити за словами, тому до наступного запуску субтитрів текст показується так, як його почуто.",
		"S_SUBS_TR_MISS_FAST": "Обрано «Швидкий», але легкий рушій перекладу не запустився, тому до наступного запуску субтитрів текст показується так, як його почуто.",
		"S_SUBS_KEY": "Сполучення клавіш",
		"S_SUBS_KEY_SUB": "Запускає і зупиняє субтитри з будь-якого вікна",
		"S_SUBS_SAVE": "Зберігати розшифровку",
		"S_SUBS_SAVE_SUB": "Один текстовий файл на кожен запуск у теці transcripts поруч із програмою, а з увімкненим перекладом — другий, з перекладом",
		"S_SUBS_FOLDER": "Тека розшифровок",
		"S_SUBS_WINDOW": "Вікно субтитрів",
		"S_SUBS_ROWS": "Рядків тексту",
		"S_SUBS_SIZE": "Розмір тексту",
		"S_SUBS_SIZE_S": "Дрібний",
		"S_SUBS_SIZE_M": "Середній",
		"S_SUBS_SIZE_L": "Великий",
		"S_SUBS_BOX": "Розмір вікна",
		"S_SUBS_BOX_SUB": "тягніть краї та кути вікна мишею; розмір запам'ятовується для кожної роздільності екрана, а «Рядків тексту» діє, доки його немає",
		"S_SUBS_BOX_BTN": "Повернути розмір",
		"S_SUBS_BOX_DONE": "Вікно повернеться до розміру за замовчуванням",
		"S_SUBS_FREE": "Своє місце",
		"S_SUBS_FREE_SUB": "вікно можна перетягнути будь-куди, місце запам'ятовується для кожної роздільності екрана",
		"S_SUBS_POS": "Де показувати вікно",
		"S_SUBS_POS_SCHEME_SUB": "клацніть по екрану — вікно стане туди",
		"S_SUBS_POS_DRAG_SUB": "тягніть позначку або саме вікно мишею — воно стане будь-де",
		"S_SUBS_MON": "Екран",
		"S_SUBS_MON_SUB": "на якому моніторі показувати вікно субтитрів",
		"S_TITLE": "{app} — налаштування", "S_DICT_HINT": "Терміни, імена та абревіатури через кому — підказка слуху, не команди. Працює для Whisper; російська мова через GigaAM це ігнорує. Типовий набір іде за мовою розпізнавання, доки ви не впишете своє.",
		"S_TR_DEFAULT": "Змінити мову текстового виводу", "S_TR_TARGET": "Мова текстового виводу за замовчуванням", "S_TR_ASK": "Питати мову текстового виводу", "S_TR_ASK_NEVER": "Не питати — перекладати одразу",
		"S_SRCLANG_SUB": "нею ви говорите; вона визначає модель розпізнавання",
		"S_TR_LANGS_SUB": "ці мови будуть кнопками на смужці під час вставлення",
		"S_TR_UNAVAIL": "%s не вміє перекладати — текст залишиться мовою вихідного мовлення",
		"S_TR_GET_WHISPER": "Завантажити %s для перекладу (%d МБ)",
		"S_TR_STANDIN": "%s не вміє перекладати — на смужці запропонує %s",
		"S_TR_LOCK": "%s не можна прибрати зі списку — це мова текстового виводу за замовчуванням. Виберіть іншу мову за замовчуванням, і тоді %s можна буде виключити.",
		"S_TR_LOCK_OK": "Зрозуміло",
		"S_TR_ONE": "Позначено кілька мов, але без запитання переклад завжди йтиме в одну — %s (мова виводу за замовчуванням). Решта залишаться позначеними, але вимкненими.",
		"S_TR_NOMODEL": "%s не вміє перекладати. Якщо продовжити, переклад буде вимкнено й недоступний, поки працює ця модель.",
		"S_TR_CONFIRM": "Підтвердити",
		"S_TR_ASK_ALWAYS": "Питати щоразу", "S_TR_ASK_TIMEOUT": "Питати, з таймаутом", "S_TR_SECONDS": "Таймаут, с",
		"S_TR_LANGS": "Мови в діалозі",
		"S_LLM_HINT": "Позначені профілі застосовуються по черзі, зверху вниз, під час звичайного диктування. Нічого не позначено — текст вставляється як є.",
		"S_PROF_ADD": "Додати", "S_PROF_NAME": "Ім'я", "S_PROF_PROMPT": "Промпт", "S_PROF_TEST": "Перевірка",
		"S_PROF_EDIT": "Редагувати", "S_PROF_CLOSE": "Згорнути",
		"S_CONFIRM_DEL": "Видалити модель «%s»? Її можна буде завантажити знову.", "S_FREE": "вільно",
		"S_SUB_PROMPTS":    "Промпти",
		"S_SUB_DICT":       "Словник", "S_UPD": "Оновлення", "S_UPD_CHECK": "Перевірити оновлення", "S_UPD_AUTO": "Перевіряти під час запуску",
		"S_UPD_NONE": "Встановлено останню версію", "S_BADGE_MODELS": "Встановлені моделі", "S_BADGE_MISS": "Модель не завантажена", "S_BADGE_SYSTEM": "Попередження — потрібна увага", "S_BADGE_HIST": "Записів в історії", "S_LOG_OPEN": "Відкрити лог", "S_LOG": "Журнал роботи", "S_LOG_SUB": "усе, що застосунок пише про себе", "S_UPD_AVAIL": "Доступна версія %s.",
		"S_UPD_GO": "Оновити", "S_UPD_ERR": "Не вдалося перевірити оновлення", "S_UPD_DL": "Завантажую оновлення…",
		"S_AUTHOR_HTML": "<p style=\"font-size:15px;letter-spacing:2px\"><b>Vitalii Yemets</b></p>" +
			"<p>Автор і розробник {app} — локального диктувальника для Windows: голос перетворюється на текст просто в позиції курсора, без хмар і підписок.</p>" +
			"<p>Проєкт відкритий: вихідний код, збірка та свіжі версії — на GitHub.</p>" +
			"<ul>" +
			"<li>Репозиторій: <span class=\"lnk\" onclick=\"appRepoLink()\">github.com/Vitalii-Yemets/holdtotype</span></li>" +
			"<li>Профіль автора: <span class=\"lnk\" onclick=\"appAuthorLink()\">github.com/Vitalii-Yemets</span></li>" +
			"</ul>" +
			"<p>Знайшли помилку або маєте ідею — створіть issue в репозиторії.</p>",
		"S_RAM": "Пам'ять комп'ютера:", "S_HF_PH": "Назва моделі — наприклад, qwen2.5 instruct",
		"S_FIT_OK": "поміститься", "S_FIT_WARN": "впритул", "S_FIT_BAD": "не вистачить пам'яті",
		"S_NO_LLM":      "Ще не встановлено жодної моделі — знайдіть і завантажте в полі пошуку нижче.",
		"S_NO_LLM_PROF": "Промпти стануть доступні після встановлення моделі — блок «Модель» вище на цій вкладці.",
		"S_UPDATED":     "Дата останнього оновлення моделі",
		"S_HOTKEY":      "Сполучення клавіш", "S_CHANGE": "Змінити…", "S_UILANG": "Мова інтерфейсу", "S_AUTO": "Як у системі",
		"S_SEC_SOUND": "Звук", "S_BEEP": "Звукові сигнали запису", "S_SOUND": "Сигнал",
		"S_SND_SPEECH": "Голос Windows", "S_SND_CHIME": "Дзвіночок", "S_SND_SOFT": "М'який", "S_SND_MARIMBA": "Марімба",
		"S_SND_BLIP": "Бліп", "S_SND_POP": "Поп",
		"S_AUTOENTER": "Enter після вставлення (автовідправлення)", "S_RESTORE": "Відновлювати буфер обміну після вставлення",
		"S_NAV_HISTORY": "Історія", "S_HIST_ON": "Зберігати історію диктувань", "S_HIST_ON_SUB": "лише текст, на цьому комп'ютері; звук не зберігається ніколи",
		"S_HIST_DAYS": "Скільки днів зберігати", "S_HIST_MAX": "Скільки записів зберігати",
		"S_HIST_SKIP": "Не записувати з цих програм", "S_HIST_SKIP_SUB": "через кому: keepass.exe, 1password.exe", "S_SKIP_ADD_DLG": "Додавання програми", "S_SKIP_EDIT_DLG": "Зміна програми", "S_SKIP_NAME": "Назва програми", "S_SKIP_NAME_SUB": "Файл без шляху: keepass.exe. Зірочка в кінці ловить усі версії: 1password*", "S_SKIP_OPEN": "Відкриті зараз програми", "S_SKIP_REFRESH": "Оновити список", "S_SKIP_PICKED": "Вибрано %d з %d", "S_SKIP_NONE": "Нічого не вибрано", "S_SKIP_EMPTY": "Список порожній — історія пишеться з усіх програм", "S_SKIP_ADD_BTN": "Додати програму", "S_SKIP_HINT": "Те, що надиктовано в ці програми, до історії не потрапляє. Сама вставка працює як завжди.",
		"S_HIST_LIST": "Записи", "S_HIST_CLEAR": "Очистити", "S_HIST_TILL": "до %s", "S_HIST_TILL1": "до завтра", "S_HIST_TILL_FULL": "Буде видалено %s — строк зберігання %s", "S_HIST_LIST_HINT": "Те, що надиктовано: скопіювати, вставити в будь-яке вікно або видалити.", "S_HIST_COPY": "Копіювати",
		"S_HIST_KEEP": "Скільки зберігати",
		"S_UNIT_MIN": "хвилин",
		"S_UNIT_HOUR": "годин",
		"S_UNIT_DAY": "днів",
		"S_HIST_FIND": "Знайти в історії…", "S_HIST_EMPTY": "Історії поки немає", "S_HIST_ASK": "Видалити всю історію диктувань?",
		"S_SEC_CMD": "Голосові команди", "S_CMD_HINT": "Сказане перетворюється на перенесення рядка, знак, скасування, стирання останньої вставки або оформлення фрази замість того, щоб потрапити в текст. Шукаються цілими словами, застосовуються згори вниз, уже після замін; команди оформлення працюють у кінці диктування.",
		"S_CMD_ADD": "Додати команду", "S_CMD_PRESET": "Додати звичайні", "S_CMD_PH": "фраза, яку ви промовите",
		"S_CMD_NEWLINE": "перенесення рядка", "S_CMD_PARAGRAPH": "новий абзац", "S_CMD_TEXT": "підставити текст", "S_CMD_CANCEL": "скасувати диктування",
		"S_CMD_TEXT_PH": "що підставити", "S_CMD_EMPTY": "Команд поки немає", "S_CMD_DEL": "Видалити команду",
		"S_CMD_P_NEWLINE": "новий рядок", "S_CMD_P_PARAGRAPH": "новий абзац", "S_CMD_P_CANCEL": "скасувати",
		"S_CMD_UNDO": "стерти останню вставку", "S_CMD_HEADING": "зробити заголовком", "S_CMD_LIST": "зробити списком",
		"S_CMD_CAPITAL": "перша літера велика", "S_CMD_QUOTES": "взяти в лапки", "S_CMD_NOSTOP": "прибрати крапку в кінці",
		"S_CMD_HEADING_PH": "знак перед заголовком, наприклад #", "S_CMD_LIST_PH": "слова перед останнім пунктом, наприклад і", "S_CMD_QUOTES_PH": "відкривальні й закривальні лапки, наприклад «»",
		"S_CMD_END_NOTE": "Скажіть у кінці диктування; сказана окремо, команда оформить наступне.",
		"S_CMD_UNDO_NOTE": "Скажіть окремо. Стирає останню вставку, якщо ви відтоді нічого не друкували й не клацали, а вікно те саме; текст, що вже був у вікні, не зачіпається ніколи.",
		"S_CMD_P_UNDO": "видали це", "S_CMD_P_HEADING": "як заголовок", "S_CMD_P_LIST": "як список", "S_CMD_P_CAPITAL": "з великої літери",
		"S_CMD_P_QUOTES": "в лапках", "S_CMD_P_NOSTOP": "без крапки", "S_CMD_P_AND": "і, й, та", "S_CMD_P_MARKS": "«»",
		"S_SEC_REPLACE": "Заміни після розпізнавання", "S_REPLACE_HINT": "Те, що почулося неправильно, стає тим, що ви мали на увазі — одразу після розпізнавання, до промптів. Застосовуються згори вниз.",
		"S_REPL_WHOLE_FULL": "Лише цілі слова", "S_REPL_CASE_FULL": "Враховувати регістр", "S_CMD_ACTION": "Дія",
		"S_FM_ADD": "Додати",
		"S_TIP_REPL_LANG": "Правило діє, лише коли диктування йде вибраною мовою. «всі мови» — діє завжди.",
		"S_TIP_REPL_CASE": "Великі й малі літери різняться: «гіт» і «Гіт» — різні слова. Вимкнено — регістр не важливий.",
		"S_TIP_REPL_WHOLE": "Заміна спрацьовує, лише якщо текст стоїть окремим словом. Вимкнено — шукається й усередині інших слів.",
		"S_TIP_CMD_ACTION": "Що станеться, коли ви промовите фразу: перенесення рядка, новий абзац, підстановка свого тексту, скасування диктування, стирання останньої вставки або оформлення фрази — заголовком, списком, з великої літери, в лапках чи без крапки.",
		"S_LIST_FILTER_PH": "знайти…",
		"S_REPL_DEL": "Видалити заміну",
		"S_LIST_NOTHING": "Нічого не знайдено: «%s»",
		"S_FM_T_REPL_ADD": "Додавання заміни", "S_FM_T_REPL_EDIT": "Зміна заміни",
		"S_FM_T_CMD_ADD": "Додавання команди", "S_FM_T_CMD_EDIT": "Зміна команди",
		"S_MT_DEL": "Видалення моделі", "S_MT_DEL_PROMPT": "Видалення промпту", "S_MT_DL": "Завантаження моделі",
		"S_MT_TR_OFF": "Вимкнення перекладу", "S_MT_TR_ONE": "Переклад без запитання", "S_MT_TR_LOCK": "Мова виводу за замовчуванням",
		"S_MT_REMOTE": "Віддалений сервер", "S_MT_POST": "Зовнішній сервер", "S_MT_HIST": "Очищення історії",
		"S_MT_RESET": "Скидання налаштувань", "S_MT_EXE": "Шлях до сервера",
		"S_DICT_ADD": "Додати слово", "S_FM_T_DICT_ADD": "Додавання слова", "S_DICT_EMPTY": "Слів поки немає",
		"S_DICT_ADD_PH": "слово або кілька через кому",
		"S_DICT_NOMODEL": "Поточна модель %s не підтримує словник — його читають лише моделі Whisper.",
		"S_OV_FREE": "Своє місце", "S_OV_FREE_SUB": "смужку можна перетягнути будь-куди",
		"S_OVPOS_DRAG_SUB": "тягніть смужку мишею — вона стане будь-де",
		"S_OVMON_N": "Екран %d",
		"S_POST_ENABLE": "Увімкнути постобробку",
		"S_API_SUM_URL": "адреса", "S_API_SUM_MODEL": "модель", "S_API_SUM_KEY": "ключ", "S_API_SUM_TIMEOUT": "очікування",
		"S_API_SUM_STATE": "стан", "S_API_NO_MODEL": "не вказано",
		"S_API_NONE": "не налаштований — постобробка йде локально",
		"S_POSTAPI_SETUP": "Налаштувати", "S_API_EDIT": "Змінити", "S_API_KEY_DEL": "Видалити ключ", "S_API_DLG": "Зовнішній сервер",
		"S_LLM_BLOCK": "Встановлені моделі", "S_LLM_IN_MEM": "у памʼяті", "S_LLM_EJECT": "Вивантажити з памʼяті", "S_LLM_FOUND": "знайдено %d", "S_LLM_NOSEARCH": "пошук не запускали", "S_LLM_SEARCH_HINT": "Введіть назву моделі та натисніть «Знайти»", "S_LLM_INSTALLED": "встановлені",
		"S_LLM_SUM_MODEL": "модель", "S_LLM_SUM_SIZE": "розмір", "S_LLM_SUM_COUNT": "встановлено", "S_LLM_SUM_RAM": "пам'ять",
		"S_LLM_NOPICK": "не вибрана", "S_NO_PROMPTS": "Промптів поки немає", "S_PROF_DRAG": "перетягніть, щоб змінити порядок",
		"S_PROF_NAME_PH": "як назвати промпт", "S_PROF_TEST_PH": "напишіть фразу для перевірки",
		"S_PF_NEW": "Новий промпт", "S_PF_EDIT": "Зміна промпту",
		"S_POST_NO_MODEL": "увімкнено, але модель не вибрано", "S_POST_NO_API": "увімкнено, але сервер не налаштовано", "S_POST_BAD": "сервер не відповів: %s", "S_POST_NO_PROMPT": "увімкнено, але не позначено жодного промпту", "S_API_TEST": "Тест з'єднання", "S_API_TEST_RUN": "Перевіряю…", "S_API_TEST_OK": "Сервер відповів", "S_API_CLEAR": "Очистити", "S_API_CLEAR_ASK": "Видалити адресу, модель і ключ зовнішнього сервера? Постобробка повернеться до локальної моделі.", "S_RAM_AVAIL": "Доступно памʼяті %s ГБ із %s ГБ", "S_RAM_OF": "%s ГБ із %s ГБ",
		"S_REPL_ADD": "Додати заміну", "S_REPL_FROM_PH": "гіт хаб", "S_REPL_TO_PH": "GitHub",
		"S_REPL_WHOLE": "цілі слова", "S_REPL_CASE": "регістр", "S_REPL_EMPTY": "Замін поки немає",
		"S_PASTE_DELAY": "Затримка перед вставкою", "S_PASTE_DELAY_SUB": "коли програма не встигає прийняти текст",
		"S_OVPOS": "Де показувати смужку", "S_OVPOS_SUB": "біля курсора — поряд із місцем введення; якщо застосунок його не показує, поряд із вказівником миші",
		"S_OVPOS_CARET": "Біля курсора",
		"S_OVTEXT": "Показувати розпізнаний текст", "S_OVTEXT_SUB": "у смужці після вставки, замість кількості символів",
		"S_OVERLAY": "Показувати смужку", "S_OVERLAY_SUB": "під час диктування на екрані видно, що триває запис", "S_TYPEMODE": "Посимвольне введення (для полів без вставлення)",
		"S_RECLANG": "Мова вихідного мовлення", "S_RECAUTO": "Автовизначення",
		"S_LANG_KEY": "Своє сполучення", "S_LANG_KEY_SET": "Призначити…", "S_LANG_KEY_CLEAR": "Прибрати сполучення", "S_LANG_KEY_HINT": "Утримуйте його, щоб диктувати цією мовою її моделлю. Основне сполучення й далі використовує мову вихідного мовлення, вибрану вище.",
		"S_DL": "Завантажити", "S_DEL": "Видалити",
		"S_M_BASE": "швидка, для слабких ПК", "S_M_SMALL": "баланс швидкості й точності", "S_M_MED": "Whisper для будь-якої мови; та, що перекладає", "S_M_TURBO": "максимум точності на CPU", "S_M_GIGAAM": "точніша російською, сама ставить розділові знаки", "S_M_PARAKEET": "25 європейських мов, сама ставить розділові знаки",
		"S_MIC_CHECK": "Перевірити мікрофон", "S_MIC_CHECK_SUB": "три секунди запису та розбір: гучність, перевантаження, чи є мовлення", "S_MIC_CHECKING": "Перевіряю…",
		"S_MCHECK": "Перевірити встановлені моделі", "S_MCHECK_SUB": "звіряє файли з еталонними сумами; пошкоджену модель треба видалити й скачати знову", "S_MCHECK_GO": "Перевірити", "S_MCHECK_RUN": "Перевіряю…",
		"S_IDLE_UNLOAD": "Вивантажувати моделі під час простою",
		"S_IDLE_UNLOAD_SUB": "якщо вибраний час не було ні диктування, ні субтитрів, моделі звільняють пам'ять; наступне диктування завантажить модель знову, і текст з'явиться на кілька секунд пізніше",
		"S_IDLE_NEVER": "не вивантажувати",
		"S_IDLE_5": "через 5 хвилин",
		"S_IDLE_10": "через 10 хвилин",
		"S_IDLE_30": "через 30 хвилин",
		"S_IDLE_60": "через годину",
		"S_HIST_INSERT": "Вставити",
		"S_MIC": "Мікрофон", "S_MIC_DEFAULT": "Системний за замовчуванням", "S_MIC_REFRESH": "Оновити список",
		"S_MIC_LEVEL": "Рівень сигналу", "S_MIC_QUIET": "тихо",
		"S_THREADS": "Потоки CPU", "S_MINMS": "Мін. запис, мс", "S_MAXSEC": "Макс. запис, с",
		"S_AUTOSTART": "Запускати whisper-server автоматично", "S_PORT": "Порт", "S_SERVEREXE": "Шлях до whisper-server", "S_SERVEREXE_SUB": "заповнюється самотужки; змінюйте, лише якщо сервер лежить в іншому місці", "S_EXE_RESET": "Скинути", "S_EXE_WARN": "Застосунок знаходить whisper-server поруч із собою. Зі шляхом, вписаним вручну, після перенесення теки розпізнавання перестане запускатися. Змінити?", "S_RESET_ALL": "Скинути налаштування", "S_RESET_ALL_SUB": "усе, крім моделей та історії, повертається до заводського", "S_RESET_ALL_BTN": "Скинути", "S_RESET_ALL_ASK": "Повернути всі налаштування до заводських? Моделі, історія та промпти залишаться.", "S_RELOAD_CFG": "Перечитати config.json", "S_RELOAD_CFG_SUB": "якщо файл правили руками", "S_RELOAD_CFG_BTN": "Перечитати", "S_UPD_FOUND": "Є версія %s", "S_THEME": "Колір", "S_THEME_SUB": "колір вікна, смужки та значка в лотку", "S_THEME_GREEN": "Зелений", "S_THEME_AMBER": "Бурштиновий", "S_THEME_BLUE": "Синій", "S_THEME_PINK": "Рожевий", "S_THEME_EDITOR": "Редактор", "S_THEME_NEON": "Неон", "S_WND_MAX": "Розгорнути на весь екран", "S_WND_RESTORE": "Повернути попередній розмір", "S_WND_MIN": "Згорнути в лоток", "S_WND_CLOSE": "Закрити вікно", "S_SKIN": "Дизайн", "S_SKIN_SUB": "шрифт, форма, ефекти та анімація", "S_SKIN_TERMINAL": "Термінал", "S_SKIN_SOFT": "М'який", "S_SKIN_PAPER": "Документ", "S_SKIN_FLUENT": "Fluent", "S_SKIN_STUDIO": "Студія",
		"S_SERVERURL": "Зовнішній сервер (URL)", "S_URLHINT": "Якщо задано — свій сервер не запускається",
		"S_STT_SRV": "Сервер розпізнавання",
		"S_STT_SRV_HINT": "Whisper-моделі запускає окрема програма. Вона може працювати на цьому комп’ютері або на іншому — виберіть, який використати.",
		"S_SRV_LOCAL": "На цьому комп’ютері",
		"S_SRV_REMOTE": "На іншому комп’ютері",
		"S_SRV_REMOTE_HINT": "Той самий whisper-server, запущений деінде: домашній сервер, машина з відеокартою, сусідній комп’ютер.",
		"S_SRV_K_AUTO": "автозапуск",
		"S_SRV_K_FILE": "файл",
		"S_SRV_K_ADDR": "адреса",
		"S_SRV_K_CHECK": "перевірка",
		"S_SRV_NEAR": "whisper-server.exe поряд із застосунком",
		"S_SRV_NOADDR": "не задано",
		"S_SRV_NOCHECK": "не перевіряли",
		"S_SRV_LOCAL_DLG": "Локальний сервер розпізнавання",
		"S_SRV_ADDR": "Адреса сервера",
		"S_SRV_ADDR_SUB": "адреса whisper-server на іншій машині, разом із портом",
		"S_SRV_ON": "увімкнено",
		"S_SRV_OFF": "вимкнено",
		"S_SRV_K_THREADS": "потоки CPU",
		"S_SRV_K_PORT": "порт",
		"S_SRV_DOWN": "Розпізнавання недоступне",
		"S_SRV_DOWN_WHY": "віддалений сервер розпізнавання не налаштовано — задайте адресу в налаштуваннях",
		"S_SRV_DOWN_GO": "Відкрити налаштування сервера",
		"S_SRV_WARN_NOW": "Диктування зараз не працює: вибрано віддалений сервер, а його адреси немає.",
		"S_SRV_WARN_LATER": "Щойно буде вибрано модель Whisper, розпізнавання не працюватиме: адреси віддаленого сервера немає.",
		"S_SAVED":      "Збережено",
		"S_ABOUT_HTML": "<p><b>Голос → текст у позицію курсора.</b></p><p>Поставте курсор у поле введення, утримуйте сполучення клавіш, скажіть фразу, відпустіть — текст вставиться сам.</p><p>Повністю локально й офлайн. Технології: <b>Go + WinAPI</b>, <b>WebView2</b>, <b>whisper.cpp</b>, <b>llama.cpp</b>, <b>miniaudio</b>; моделі з Hugging Face.</p><p>Логи не перевищують ~2 МБ.</p>",
		  "S_SEARCH": "Знайти налаштування…",
		"S_GRP_GENERAL": "Загальне", "S_GRP_SPEECH": "Обробка мовлення", "S_GRP_INFO": "Відомості", "S_NAV_POST": "Постобробка", "S_NAV_HELP": "Довідка", "S_NAV_CONTACTS": "Контакти", "S_HIST_ADD": "Додати", "S_CONTACT_MAIL": "Пошта", "S_DICT_MODEL": "Модель розпізнавання", "S_LIB_ACC": "точність", "S_LIB_SPD": "швидкість",
		"S_HELP_TOC": "На цій сторінці",
		"S_HELP_TOC_SHOW": "Показати зміст — вікно стане ширшим",
		"S_HELP_TOC_HIDE": "Сховати зміст і повернути ширину вікна",
		"S_CONTACT_TITLE": "Зв’язатися",
		"S_ABOUT_DEPS": "Зовнішні модулі",
		"S_ABOUT_DEPS_HINT": "Чужий код, вбудований у застосунок, та його ліцензії. Клац по назві відкриває сторінку проєкту.",
		"S_DEP_WHISPER": "запускає моделі Whisper",
		"S_DEP_LLAMA": "постобробка тексту, моделі GGUF, переклад субтитрів на відеокарті (llama-server-gpu.exe)",
		"S_DEP_VULKAN": "заголовки й бібліотека імпорту, з якими зібрано рушій для відеокарти; саме середовище Vulkan приходить із драйвером відеокарти",
		"S_DEP_BERGAMOT": "легкий рушій перекладу на процесорі (fast-translator.exe) і його мовні пакети",
		"S_DEP_SHERPA": "рушій GigaAM, Parakeet, Canary, Qwen, Moonshine",
		"S_DEP_GGML": "тензорна бібліотека всередині whisper.cpp і llama.cpp",
		"S_DEP_ONNX": "запускає моделі всередині sherpa-onnx, а як onnxruntime.dll поруч із програмою — модель кінця речення в punct-engine.exe",
		"S_DEP_WEBVIEW": "вікно налаштувань на WebView2",
		"S_DEP_WV2RT": "компонент Windows, який малює це вікно",
		"S_DEP_MALGO": "захоплення звуку з мікрофона",
		"S_DEP_MINIAUDIO": "звуковий шар усередині malgo",
		"S_DEP_WS": "зв’язок із sherpa-server",
		"S_DEP_XSYS": "виклики WinAPI з Go",
		"S_DEP_WINLOADER": "завантаження DLL усередині go-webview2",
		"S_DEP_PLEX": "шрифт інтерфейсу",
		"S_DEP_HF": "каталог, звідки завантажуються моделі",
		"S_CONTACT_HINT": "Особисте питання — на пошту. Помилку чи ідею краще записати в репозиторії: там її бачать усі й видно, що з нею зроблено.",
		"S_CONTACT_REPO": "Репозиторій",
		"S_CONTACT_ISSUES": "Помилки та ідеї",
		"S_CONTACT_WRITE": "Написати",
		"S_CONTACT_OPEN": "Відкрити",
		"S_CONTACT_REPORT": "Повідомити",
		"S_CONTACT_COPY": "Скопіювати",
		"S_CONTACT_MAIL_WHY": "Питання, яке не для всіх: налаштування, робота, щось особисте.",
		"S_CONTACT_REPO_WHY": "Код програми, усі версії і як зібрати її самому.",
		"S_CONTACT_ISSUES_WHY": "Помилка чи ідея на виду в усіх, з відповіддю і тим, що зроблено.",
		"S_STATE_ACTIVE": "Розпізнає",
		"S_STATE_USED": "Задіяні моделі",
		"S_STATE_INST": "Встановлені локально",
		"S_STATE_INST_SUB": "моделі на диску, готові до призначення",
		"S_PRESETS": "Яка модель якій мові",
		"S_PRESETS_HINT": "Модель із рядка «Автовизначення» працює для всіх мов, яким не обрано власну — у списку вони сірі. Клацніть мову, щоб дати їй окрему модель. Вона ж визначає, якою мовою говорять, коли мову вихідного мовлення не задано.",
		"S_MFOLDER": "Своя модель",
		"S_DICT_SAVE": "Зберегти",
		"S_OWNM_SUB": "Додайте локальну модель розпізнавання мовлення",
		"S_OWNM_ONEFILE": "Один файл",
		"S_OWNM_FOLDERF": "Тека з файлами моделі",
		"S_OWNM_S1": "Відкрийте теку моделей",
		"S_OWNM_S1S": "Тека призначення:",
		"S_OWNM_S2": "Скопіюйте модель",
		"S_OWNM_S2S": "Виберіть одну з підтримуваних структур",
		"S_OWNM_S3": "Перезапустіть застосунок",
		"S_OWNM_S3S": "Модель з’явиться для мов, які вона підтримує",
		"S_AS_AUTO": "як автовизначення",
		"S_REC_CHIP": "рекомендована",
		"S_BACK_AUTO": "Повернути як автовизначення",
		"S_LANGS_COUNT": "мов: %d",
		"S_LANGS_UNKNOWN": "мови: невідомі",
		"S_TR_EN": "перекладає на %d мов",
		"S_TR_LIST": "перекладає: %s",
		"S_DL_GOING": "завантажується:",
		"S_OPEN_FOLDER": "Відкрити теку",
		"S_UNLOAD_GO": "Вивантажити",
		"S_UNLOADED": "Вивантажено",
		"S_NOT_FOR_LANG": "%s не розпізнає цю мову",
		"S_MANUAL_NOTE": "Завантажити з програми не можна — ліцензія забороняє поширення. Скачайте архів за посиланням і розпакуйте в models/moonshine-uk.",
		"S_MANUAL_LINK": "Скачати самому",
		"S_HF_FIT": "лише ті, що підходять цьому комп’ютеру",
		"S_HF_HIDDEN": "приховано: %s",
		"S_WIZ_SKIP_DL": "Скачати пізніше",
		"S_WIZ_SKIP_NOTE": "Без моделі диктування не запрацює. Скачати можна на вкладці «Моделі».",
		"S_M_GIGAAM2": "попереднє покоління російської моделі: та сама швидкість, але без розділових знаків",
		"S_M_MOONUK": "українська модель Moonshine: швидка й легка, без розділових знаків",
		"S_M_LOCAL": "знайдена в теці models; характеристики невідомі, тому смужок немає",
		"S_ALL_LANGS": "усі мови",
		"S_NAV_LIBRARY": "Моделі",
		"S_LIB_COUNT": "one:%d модель|few:%d моделі|many:%d моделей|other:%d моделі",
		"S_LIB_NONE": "Поки нічого не встановлено.",
		"S_LIB_GET": "Моделі, які можна скачати",
		"S_LIB_GET_ASR": "Для диктування і субтитрів — моделі, що перетворюють голос на текст.",
		"S_LIB_GET_TRM": "Для перекладу субтитрів — моделі перекладу, рекомендуємо %s.",
		"S_LIB_GET_MOVE": "Скачана модель переходить до «Встановлені моделі».",
		"S_LIB_GET_ALL": "Усе, що є в списку програми, уже встановлено.",
		"S_LIB_HF": "Пошук на Hugging Face",
		"S_LIB_HF_HINT": "Для постобробки — моделі, що редагують текст. Знайдіть модель і скачайте: вона зʼявиться у «Встановлених моделях», а вмикають її на вкладці «Постобробка».",
		"S_LIB_USE_DICT": "використовується для диктування: %s",
		"S_LIB_USE_DICT_SUBS": "використовується для диктування: %s, і для субтитрів",
		"S_LIB_USE_SUBS": "використовується для субтитрів",
		"S_LIB_USE_POST": "використовується для постобробки",
		"S_LIB_USE_TR": "використовується для перекладу субтитрів",
		"S_LIB_UNUSED": "не використовується",
		"S_LIB_TURN_ON": "увімкнути:",
		"S_LIB_DEL_USED": "Модель «%s» зараз %s. Видалити її? Там доведеться вибрати іншу модель.",
		"S_LIB_DEL_LANGS": "Модель «%s» зараз %s. Видалити її? Замість неї працюватиме модель «Автовизначення».",
		"S_LIB_DEL_NOAUTO": "Модель «%s» зараз %s. Видалити її? Модель «Автовизначення» не встановлено — диктування цими мовами не працюватиме, доки ви її не завантажите.",
		"S_LIB_DEL_AUTO": "Модель «%s» зараз %s. Видалити її? «Автовизначення» перейде на %s.",
		"S_LIB_DEL_LAST": "Модель «%s» зараз %s. Видалити її? Іншої моделі розпізнавання на компʼютері немає — диктування не запрацює, доки не скачаєте нову.",
		"S_JUMP_BLOCK": "Вкладка «%s», блок «%s»",
		"S_JUMP_CARD": "Вкладка «%s», картка «%s»",
		"S_TERMS_PLATE": "Умови використання ↗",
		"S_HF_CLEAR": "Очистити",
		"S_HF_HAVE": "встановлена",
		"S_LANG_GET_OTHER": "Скачати іншу модель:",
		"S_LANG_NONE": "Відповідних моделей на компʼютері немає.",
		"S_NOT_INST_SIZE": "не встановлена · %s",
		"S_POST_FIND": "Знайти й скачати іншу модель:",
		"S_POST_DROP": "Видалити непотрібну:",
		"S_POST_NONE": "Моделі-редактора на компʼютері немає.",
		"S_POST_FIND_ONE": "Знайти й скачати модель:",
		"S_RAM_ABOUT": "≈%s памʼяті",
		"S_OVPOS_SCHEME_SUB": "клацніть по екрану — смужка стане туди",
		"S_OVDRAG": "Перетягніть, куди потрібно",
		"S_OVMON": "Екран",
		"S_OVMON_SUB": "на якому моніторі показувати смужку",
		"S_OVMON_CURSOR": "Екран із курсором",
		"S_M_NEMOTRON": "друкує під час мовлення: текст з’являється на смужці наживо; 40 мов, знаки сама",
		"S_M_TINY": "найменша і найшвидша, для дуже слабких машин; помітно менш точна",
		"S_STATE_LOADED": "Зараз у пам’яті",
		"S_STATE_WEEK": "За тиждень",
		"S_ST_SUMMARY": "Зведення", "S_ST_OVERLAY": "Смужка на екрані", "S_ST_BEEP": "Звуковий сигнал", "S_ST_AUTORUN": "Запуск із Windows", "S_ST_POST": "Постобробка", "S_ST_LOCAL": "локально", "S_ST_CHECKED": "перевірено %s", "S_ST_GB": "%s ГБ", "S_ST_MB": "%s МБ", "S_ST_ON_M": "увімкнений", "S_ST_OFF_M": "вимкнений", "S_ST_MIC_OK": "сигнал у нормі", "S_ST_MIC_BAD": "мікрофон не відповідає", "S_ST_CHECK": "Перевірити", "S_ST_RECOG": "розпізнає %s", "S_ST_VER": "Версія %s", "S_ST_LATEST": "остання", "S_ST_OUTDATED": "не остання", "S_ST_UPD_OK": "у вас остання версія", "S_ST_UPD_DL": "Завантажую оновлення…",
		"S_ST_QUICK": "Швидкі налаштування",
		"S_ST_MODELS": "Моделі",
		"S_ST_READY": "Готово до диктування",
		"S_ST_OFF": "Вимкнено в треї",
		"S_ST_OFF_SUB": "сполучення не працює, доки не увімкнете назад",
		"S_ST_ENABLE": "Увімкнути",
		"S_ST_GOTO": "Відкрити налаштування на його вкладці",
		"S_NAV_STATS": "Статистика",
		"S_STATS_TODAY": "Сьогодні",
		"S_STATS_CARD_EMPTY": "Поки жодного диктування. Тут буде видно, скільки ви надиктували і скільки часу заощадили.",
		"S_STATS_AT_WPM": "one:при %d слові на хвилину|few:при %d словах на хвилину|many:при %d словах на хвилину|other:при %d слова на хвилину",
		"S_STATS_SUMMARY": "Підсумки",
		"S_STATS_PERIOD": "Період",
		"S_STATS_PALL": "Увесь час",
		"S_STATS_PW": "Тиждень",
		"S_STATS_PM": "Місяць",
		"S_STATS_PQ": "Квартал",
		"S_STATS_PH": "Пів року",
		"S_STATS_PY": "Рік",
		"S_STATS_PCUSTOM": "Свій період",
		"S_STATS_IN_W": "За тиждень",
		"S_STATS_IN_M": "За місяць",
		"S_STATS_IN_Q": "За квартал",
		"S_STATS_IN_H": "За пів року",
		"S_STATS_IN_Y": "За рік",
		"S_STATS_IN_ALL": "За весь час",
		"S_STATS_FROM": "з",
		"S_STATS_TO": "по",
		"S_STATS_FROM_A": "Початок періоду",
		"S_STATS_TO_A": "Кінець періоду",
		"S_STATS_BYWEEK": "По тижнях",
		"S_STATS_BYMONTH": "По місяцях",
		"S_STATS_BYWEEK_HINT": "Слів за тиждень; поточний тиждень виділено",
		"S_STATS_CAL": "Вибір дати",
		"S_STATS_CAL_PREV": "Попередній місяць",
		"S_STATS_CAL_NEXT": "Наступний місяць",
		"S_STATS_CAL_TODAY": "Сьогодні",
		"S_STATS_WEEK_TIP": "Тиждень %s: %s",
		"S_STATS_F_COUNT": "Диктувань",
		"S_STATS_F_WORDS": "Слів",
		"S_STATS_F_SPEECH": "Хвилин мовлення",
		"S_STATS_F_SAVED": "Заощаджено",
		"S_STATS_PER": "one:≈ %d слово в кожному|few:≈ %d слова в кожному|many:≈ %d слів у кожному|other:≈ %d слова в кожному",
		"S_STATS_TODAY_N": "сьогодні %s",
		"S_STATS_WPM": "one:%d слово на хвилину|few:%d слова на хвилину|many:%d слів на хвилину|other:%d слова на хвилину",
		"S_STATS_WPM_LBL": "Якщо друкувати",
		"S_STATS_WPM_SUB": "час набору мінус час мовлення",
		"S_STATS_WHY": "набір %s − мовлення %s",
		"S_STATS_WHY_NONE": "набір %s не довший за мовлення %s",
		"S_STATS_BYDAY": "По днях",
		"S_STATS_BYDAY_HINT": "Слів за день; сьогоднішній день виділено",
		"S_STATS_BYMONTH_HINT": "Слів за місяць; поточний місяць виділено",
		"S_STATS_LANGS": "Мови",
		"S_STATS_LANGS_HINT": "Частка слів кожною мовою",
		"S_STATS_APPS": "Програми",
		"S_STATS_APPS_HINT": "Куди диктували: частка слів",
		"S_STATS_OTHER": "Інші",
		"S_STATS_SPEED": "Швидкість",
		"S_STATS_SPEED_HINT": "Скільки в середньому чекати на текст після того, як відпустили клавішу",
		"S_STATS_SUBS": "Субтитри",
		"S_STATS_LISTENED": "Слухали",
		"S_STATS_TRANSLATED": "Перекладали",
		"S_STATS_TR_SHARE": "%s часу",
		"S_STATS_PAIRS_HINT": "Переклад за парами мов",
		"S_STATS_PRIVACY": "Статистика зберігається лише на цьому комп'ютері: числа за днями, без тексту диктувань.",
		"S_STATS_RESET": "Скинути статистику",
		"S_STATS_RESET_ASK": "Скинути всю статистику? Числа за всі дні буде видалено, повернути їх не можна.",
		"S_MT_STATS": "Скидання статистики",
		"S_STATS_EMPTY_TITLE": "Поки жодного диктування",
		"S_STATS_EMPTY_SUB": "Затисніть сполучення клавіш і говоріть. Після першого диктування тут з'являться слова за днями, мови, програми та швидкість розпізнавання.",
		"S_STATS_WORDS": "one:%d слово|few:%d слова|many:%d слів|other:%d слова",
		"S_STATS_DICTS": "one:%d диктування|few:%d диктування|many:%d диктувань|other:%d диктування",
		"S_STATS_SEC": "%s с",
		"S_STATS_H": "%s год",
		"S_STATS_M": "%s хв",
		"S_STATS_HM": "%s год %s хв",
		"S_ST_HOTKEY_GO": "Змінити сполучення",
		"S_ST_UPD_LAST": "Версія %s — остання",
		"S_ST_UPD_HAVE": "Доступна версія %s",
		"S_ST_MEM": "Вільно %s ГБ з %s",
		"S_ST_MEM_SUB": "у памʼяті: %s · на диску: %s, %s ГБ",
		"S_ST_MEM_NONE": "нічого",
		"S_ST_LANG": "Мова мовлення",
		"S_ST_ASR": "Розпізнавання",
		"S_ST_ON": "увімкнено",
		"S_ST_OFF_W": "вимкнено",
		"S_ST_ON_F": "увімкнена",
		"S_ST_OFF_F": "вимкнена",
		"S_ST_ACTIVE": "активна",
		"S_ST_IDLE": "не запускається",
		"S_ST_DISK": "лежить на диску, %s",
		"S_ST_AUTORUN_SUB": "застосунок не підніметься сам",
		"S_ST_OVERLAY_SUB": "видно під час запису",
		"S_REPL_LANG": "Мова правила",
		"S_REPL_LANG_ALL": "усі мови",
		"S_M_CANARY": "англійська, німецька, іспанська, французька — і сама перекладає між ними",
		"S_M_QWEN3": "близько 30 мов, сама ставить знаки; найважча і найточніша в каталозі",
		"S_POSTAPI": "Зовнішній сервер",
		"S_POST_HINT": "Править розпізнаний текст за промптами: прибирає слова-паразити, лагодить пунктуацію, змінює стиль. Вимкнено — текст вставляється як розпізнано.",
		"S_POST_MODEL": "Модель",
		"S_SRC_LOCAL": "Локальна",
		"S_SRC_USED": "використовується",
		"S_HF_GO": "Знайти",
		"S_POSTAPI_HINT": "Типово порожньо — вся постобробка локальна. Впишіть адресу, і промпти виконуватиме зовнішній сервер: OpenAI, Groq, власний vLLM — будь-що із сумісним API.",
		"S_POSTAPI_URL": "Адреса",
		"S_POSTAPI_URL_SUB": "порожньо = локальна модель; приклад: https://api.openai.com/v1",
		"S_POSTAPI_MODEL": "Модель",
		"S_POSTAPI_KEY": "Ключ API",
		"S_POSTAPI_KEY_SET": "ключ збережено (зашифровано Windows DPAPI)",
		"S_POSTAPI_KEY_NONE": "ключа немає",
		"S_POSTAPI_SAVE": "Зберегти ключ",
		"S_POSTAPI_TIMEOUT": "Очікування відповіді", "S_SEC_SHORT": "сек",
		"S_POSTAPI_WARN": "⚠ Розпізнаний текст диктувань ітиме на цю адресу. Звук не виходить ніколи. Ключ зберігається зашифрованим.",
		"S_POSTAPI_ASK": "Надсилати розпізнаний текст на %s? Звук залишиться на компʼютері, але текст виходитиме назовні.",
		"S_POSTAPI_BADGE": "зовнішній сервер",
		"S_NOT_INSTALLED": "не встановлено",
		"S_NAV_STATE": "Стан", "S_NAV_DICT": "Керування і поведінка", "S_NAV_MIC": "Мікрофон", "S_NAV_MODELS": "Мови",
		"S_NAV_TEXT": "Правила", "S_NAV_TR": "Переклад", "S_NAV_SYSTEM": "Система", "S_NAV_ABOUT": "Про програму",
		"S_STATE_HINT": "тримайте й говоріть — текст з'явиться там, де стоїть курсор",
		"S_STATE_PROC": "Постобробка",
		"S_CHANGE_MODEL": "Змінити", "S_PICK_MODEL": "Підібрати", "S_STATE_GET": "Завантажити",
		"S_RETRY": "Повторити", "S_BERR_OPEN": "Відкрити налаштування сервера",
		"S_STATE_LAST": "Останнє диктування", "S_STATE_COPY": "Копіювати", "S_STATE_MEM": "Пам'ять",
		"S_STATE_MEM_SUB": "моделі лишаються в пам'яті, перша фраза йде без затримки",
		"S_HOTMODE":       "Режим", "S_HOTMODE_HOLD": "утримання", "S_HOTMODE_TOGGLE": "перемикач",
		"S_SUB_HOTMODE": "тримайте клавіші або натисніть раз, щоб почати, і раз, щоб зупинити",
		"S_SILENCE":     "Зупинка через тишу", "S_SILENCE_MS": "Пауза до зупинки, мс",
		"S_SUB_SILENCE": "режим «перемикач»: коли ви вже щось сказали, пауза завершує запис, ніби ви знову натиснули клавіші",
		"S_SUB_SILENCE_MS": "скільки можна мовчати; до ваших перших слів запис не зупиниться",
		"S_SUB_MINMS":   "відсікає випадкові натискання",
		"S_SUB_ENTER":   "надсилає повідомлення одразу",
		"S_SUB_CLIP":    "зображення й файли повертаються як були",
		"S_SUB_TYPE":    "допомагає там, де поле не приймає вставку",
		"S_SEC_OVERLAY": "Смужка на екрані",
		"S_SUB_THREADS": "більше потоків не завжди швидше — виміряйте на своїй машині",
		"S_SEC_LLM":     "Модель-редактор",
		"S_PUNCT":       "Розділові знаки й великі літери", "S_SUB_PUNCT": "звідки беруться розділові знаки й великі літери",
		"S_PUNCT_MODEL": "від моделі", "S_PUNCT_LLM": "від моделі-редактора", "S_PUNCT_OFF": "прибирати",
		"S_SUB_TRTARGET": "у неї перекладається текст; у діалозі на смужці вона запропонована першою",
		"S_REMOTE_ABOUT": "Задано віддалений сервер: звук іде на нього, і обіцянка вище не діє, поки він увімкнений.",
		"S_SUB_UPD":      "єдиний мережевий запит, окрім завантаження моделей",
		"S_SEC_SERVICE":  "Службове", "S_SUB_AUTOSTART": "вимкніть, якщо запускаєте сервер самі",
		"S_SUB_PORT":     "розпізнавач перезапуститься сам",
		"S_MODEL_READY":  "Модель завантажено — оберіть її, щоб перемкнутися",
		"S_REMOTE_WARN":  "Звук ітиме на цей сервер. Локальний режим вимкнено.",
		"S_REMOTE_ASK":   "Аудіо перестане оброблятися на цьому комп'ютері й надсилатиметься на %s. Увімкнути віддалений режим?",
		"S_REMOTE_BADGE": "ВІДДАЛЕНО",
		"S_OK":           "Так", "S_CANCEL": "Скасувати", "S_DL_START": "Завантажити", "S_DL_CANCEL": "Скасувати завантаження",
		"S_DL_ASK":    "Модель «%s» не завантажена (%s). Почати завантаження?",
		"S_NOT_FOUND": "нічого",   "S_HELP_HTML": "<p class=\"wh\" id=\"s-what\">Що це таке</p>" +
			"<p>Ви говорите, а слова з'являються там, де блимає курсор. Наче ви їх надрукували, тільки швидше.</p>" +
			"<p class=\"hdim\">Виглядає це так. Ви клацаєте в поле, де зазвичай друкуєте: у листі, у чаті, у рядку пошуку, у документі. Затискаєте дві клавіші й промовляєте фразу звичайним голосом. Відпускаєте. За секунду фраза вже стоїть у полі. Нікуди не треба перемикатися й нічого не треба копіювати: застосунок працює поверх будь-яких програм і чекає на свої клавіші у фоні.</p>" +
			"<p class=\"hdim\">Усе рахує ваш компʼютер. Голос не зберігається: він живе кілька секунд у памʼяті, перетворюється на текст і зникає. В інтернет застосунок виходить, лише коли ви завантажуєте модель, модель перекладу чи мовний пакет, шукаєте модель на Hugging Face і коли він перевіряє, чи не вийшла нова версія; перевірку можна вимкнути. Решта йде в мережу, лише якщо ви самі вибрали зовнішній сервер для розпізнавання, постобробки чи перекладу субтитрів.</p>" +
			"<p class=\"hdim\">Слово «модель» далі траплятиметься часто. Це просто файл, який уміє розбирати мовлення. Він завантажується один раз і лежить у теці поруч із застосунком; що більший файл, то точніше він чує і то повільніше працює. Моделі завантажують, вивантажують із памʼяті та видаляють на вкладці «Моделі»; на вкладках «Мови», «Постобробка» і «Субтитри й переклад» їх лише вибирають зі встановлених.</p>" +
			"<p class=\"wh\" id=\"s-flow\">Що відбувається, коли ви відпустили клавіші</p>" +
			"<div class=\"hflow\">" +
			"<span>запис</span><em>→</em><span>розпізнавання</span><em>→</em><span>заміни</span><em>→</em><span>команди</span><em>→</em><span>переклад</span><em>→</em><span>редагування</span><em>→</em><span>вставлення</span>" +
			"</div>" +
			"<p>Зазвичай це секунда-дві, і розбиратися в кроках немає потреби. Але якщо текст колись вийде не таким, як ви чекали, за цим ланцюжком легко зрозуміти, що саме його змінило.</p>" +
			"<ul>" +
			"<li><b>Запис.</b> Поки клавіші затиснуті, застосунок слухає мікрофон. Надто коротке натискання він пропускає повз вуха, щоб випадково зачеплена клавіша не починала диктування.</li>" +
			"<li><b>Розпізнавання.</b> Голос перетворюється на літери. Цим займається модель. Для російської зазвичай працює GigaAM, для польської — Parakeet, для більшості інших мов — Nemotron, а Whisper бере на себе решту мов і переклад; це просто назви, і вибирати їх вручну не обов'язково.</li>" +
			"<li><b>Заміни.</b> Ваш особистий список «почуто → треба». Якщо модель уперто пише «гіт хаб» замість «GitHub», ви виправляєте це один раз, і далі це виправляється автоматично.</li>" +
			"<li><b>Команди.</b> Кілька фраз працюють як кнопки. Скажіть «новий рядок», і текст перейде на новий рядок, а самі ці слова в поле не потраплять.</li>" +
			"<li><b>Переклад.</b> Якщо ви його ввімкнули, ви говорите однією мовою, а в поле потрапляє текст іншою.</li>" +
			"<li><b>Редагування.</b> Необов'язковий крок. Друга модель причісує текст: прибирає «еее» і «ну типу», розставляє коми, робить формулювання діловим.</li>" +
			"<li><b>Вставлення.</b> Текст потрапляє в поле. Те, що лежало у вашому буфері обміну до диктування, повертається на місце.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Поки все це триває, унизу екрана видно вузьку смужку з назвою поточного кроку. З неї одразу зрозуміло, що застосунок зайнятий, а не завис.</p>" +
			"<p class=\"hdim\">Якщо моделі вивантажено з памʼяті — кнопкою або після простою, — запис усе одно починається одразу після натискання, а розпізнавання йде, щойно модель завантажиться: плашка тим часом показує завантаження, і текст зʼявляється на кілька секунд пізніше звичайного.</p>" +
			"<p class=\"wh\" id=\"s-first\">Перший запуск</p>" +
			"<p>Під час першого запуску застосунок проводить вас через три кроки. Це забере хвилину, а після них можна диктувати.</p>" +
			"<ul>" +
			"<li><b>Якою мовою ви диктуватимете.</b> Найважливіше запитання: за вашою відповіддю застосунок сам підбере потрібну модель і завантажить її у фоні, і видно, скільки вже готово. Якщо ця мова відрізняється від мови вікна, тут же з'явиться рядок, де можна змінити й мову інтерфейсу.</li>" +
			"<li><b>Проба.</b> Сполучення клавіш (за замовчуванням Ctrl і клавіша Windows; щоб змінити, натисніть те, що вам зручно тримати однією рукою), мікрофон із живим індикатором рівня і поле, куди можна надиктувати пробну фразу. Якщо під час мовлення індикатор не ворушиться, вибрано не той мікрофон. Поле оживає, щойно модель на місці.</li>" +
			"<li><b>Готово.</b> Перемикач «Запускати разом із Windows» — і майстер завершено.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Будь-який крок можна пропустити й повернутися до нього пізніше: усе це є в налаштуваннях. Модель докачується у фоні, навіть якщо ви пішли далі або завершили майстер раніше, ніж вона завантажилася. Якщо захочете пройти майстер наново, запустіть застосунок із ключем <code>-wizard</code>. Під час оновлення він більше не з'являється.</p>" +
			"<p class=\"wh\" id=\"s-overlay\">Смужка внизу екрана</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hpill\"><span class=\"hdot\"></span><span>Говоріть…</span><span class=\"hbars\"><i style=\"height:6px\"></i><i style=\"height:13px\"></i><i style=\"height:9px\"></i><i style=\"height:16px\"></i><i style=\"height:7px\"></i><i style=\"height:12px\"></i></span><span>✕</span></div>" +
			"<div class=\"hcap\">так застосунок показує, що чує вас</div>" +
			"</div>" +
			"<p>Під час диктування це єдине, що видно на екрані. Смужка маленька, мишу не перехоплює й працювати не заважає: вона просто розповідає, що зараз відбувається з вашою фразою.</p>" +
			"<ul>" +
			"<li><b>«Говоріть…»</b> Іде запис. Стовпчики поруч стрибають у такт голосу. Якщо вони лежать нерухомо, вас не чути, і говорити далі немає сенсу.</li>" +
			"<li><b>«Розпізнаю…»</b> Ви відпустили клавіші, працює модель. Зазвичай секунда-дві. Найперше диктування після запуску триває довше: саме тоді модель завантажується в пам'ять.</li>" +
			"<li><b>«Перекладаю…»</b> Іде переклад.</li>" +
			"<li><b>«Редагую: Cleanup (1/2)»</b> Текст править друга модель. Видно, яка саме вказівка виконується і скільки їх усього.</li>" +
			"<li><b>«Вставлено: 128 символів»</b> Готово, текст уже в полі. Смужка згасне сама за кілька секунд.</li>" +
			"<li><b>Хрестик.</b> Якщо передумали, натисніть його на будь-якому кроці. Запис викидається, і в поле нічого не потрапить.</li>" +
			"</ul>" +
			"<p class=\"hdim\">Смужку можна вимкнути, поставити в будь-який кут, прив'язати до курсора або просто перетягнути мишею туди, де вона не заважає. Усе це на вкладці «Керування і поведінка».</p>" +
			"<p class=\"wh\" id=\"s-state\">Екран «Стан»</p>" +
			"<p>Цей екран відповідає на одне запитання: чи можна диктувати просто зараз. Якщо ні, він пояснює чому й дає кнопку, яка веде туди, де це можна виправити. Перший блок — «Зведення»: готовність до диктування, субтитри, версія, памʼять і статистика. Будь-який перехід у вікні налаштувань — кнопка, стрілка чи плашка — відкриває потрібну вкладку й на пару секунд підсвічує місце, куди привів, так само як пошук у налаштуваннях підсвічує знайдене.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hcard\"><span class=\"hled\"></span><div class=\"ht\"><b>Готово до диктування</b><span>тримайте й говоріть — текст з'явиться там, де стоїть курсор</span></div><span class=\"hkey\">ctrl</span><span style=\"color:var(--dim)\">+</span><span class=\"hkey\">win</span></div>" +
			"<div class=\"hcap\">зелений квадрат означає, що застосунок чекає на свої клавіші</div>" +
			"</div>" +
			"<p>Верхня картка буває трьох видів. <b>Зелена</b>: усе гаразд, поруч нагадування про клавіші. <b>Жовта</b>: ви вимкнули застосунок через значок біля годинника, і клавіші не працюють, доки ви не натиснете «Увімкнути» тут же, на картці. <b>Червона</b>: налаштування суперечать одне одному. Вибрано розпізнавання на іншому комп'ютері, а адресу не вказано. На червоній картці кнопка «Відкрити налаштування сервера» веде до вибору сервера на вкладці «Система».</p>" +
			"<p>Нижче те, на що зазвичай лише кидають оком:</p>" +
			"<ul>" +
			"<li><b>Субтитри.</b> Картка одразу під верхньою: чи вимкнені субтитри, завантажують модель, ідуть чи перезапускаються, з моделлю і тим, як приходить текст, їхнє сполучення клавіш, якщо його задано, кнопка, яка їх запускає або зупиняє, і стрілка на вкладку «Субтитри й переклад». Під нею — перемикачі «Переклад» і «Зберігати розшифровку» та три маленькі картки розташування, ті самі, що на вкладці «Субтитри й переклад»: у два рядки, у дві колонки або лише переклад. Поки перемикач «Зберігати розшифровку» увімкнений, почуте й переклад записуються в текстові файли. Він діє одразу, навіть коли субтитри вже йдуть. Кнопка «Запустити вручну» запускає субтитри просто звідси; якщо власного сполучення в них немає, на його місці кнопка «Призначити…», яка його задає. Коли субтитри слухають вибрані програми або ще й мікрофон, рядок під заголовком називає їх — «слухають Zoom Meetings і мікрофон», — а коли жодна вибрана програма не відтворює звук, каже, на кого субтитри чекають.</li>" +
			"<li><b>Версія.</b> Номер збірки і кнопка «Перевірити»: вона питає, чи не вийшла новіша версія. Якщо вийшла, застосунок скаже про це тут же.</li>" +
			"<li><b>Пам'ять.</b> Скільки її вільно, яка модель зараз у ній сидить і скільки всі моделі важать на диску. Кнопка «Вивантажити» звільняє пам'ять негайно, наприклад перед важкою грою. Наступне диктування після цього не губиться: запис починається одразу, модель тим часом завантажується, і текст з'являється на кілька секунд пізніше.</li>" +
			"<li><b>Статистика.</b> Картка під версією і пам'яттю: скільки слів і диктувань сьогодні та за вибраний період, скільки часу цей період заощадив за вашої швидкості набору, а під числами — стовпчики слів за цей період. Період обирається кнопками в заголовку картки: «Тиждень», «Місяць», «Квартал», «Пів року», «Рік», «Увесь час» і «Свій період»; це той самий вибір, що на вкладці «Статистика», і програма його запам'ятовує. «Свій період» відкриває вкладку, де задаються дати. До першого диктування в ній один рядок про те, що тут з'явиться. Стрілка відкриває вкладку «Статистика».</li>" +
			"<li><b>Швидкі налаштування.</b> П'ять карток із найуживанішим: мікрофон, мова, смужка, звук, запуск із Windows. Вони показують, як усе налаштовано зараз, а стрілка веде на вкладку, де це змінюється. Перемикачів тут навмисно немає, щоб нічого не зачепити мимохідь.</li>" +
			"<li><b>Моделі.</b> Що встановлено, що працює саме зараз, за які мови відповідає і що просто лежить на диску.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-system\">Вкладка «Система»</p>" +
			"<p>Зовнішній вигляд застосунку, його взаємодія з Windows і кілька службових кнопок. У звичайному житті сюди заходять раз на рік.</p>" +
			"<p class=\"hsub\">Як виглядає застосунок</p>" +
			"<p>Три рядки: мова інтерфейсу, дизайн і колір. На роботу вони зовсім не впливають.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Мова інтерфейсу</td><td>Мова вікна налаштувань і написів на смужці. До мови диктування стосунку не має: вікно може бути українською, а диктувати ви будете англійською.</td></tr>" +
			"<tr><td>Дизайн</td><td>Загальний вигляд. Їх сім: «Редактор» (за замовчуванням: темно-сірий із синім), «Fluent» (як у Параметрах Windows 11), «Студія» (графіт із помаранчевим, майже без заокруглень), «М'який» (світло-бузковий, заокруглений), «Документ» (папір із синім), «Неон» (фіолетовий із градієнтом від рожевого до бірюзового) і «Термінал» (зелені літери на чорному, дужки навколо кнопок). Усі сім набрано одним шрифтом, IBM Plex Mono. Його обирають карткою: у кожній — маленьке вікно в цьому дизайні та його назва, і вікно налаштувань змінюється одразу.</td></tr>" +
			"<tr><td>Колір</td><td>Відтінок лише для дизайну «Термінал»: зелений, бурштиновий, синій, рожевий. Того самого кольору будуть смужка і значок біля годинника. В інших дизайнів кольори свої, і цей рядок ховається.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Запуск і оновлення</p>" +
			"<p>Тут вирішується, чи стартує застосунок разом із системою і чи стежить він за новими версіями.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Запускати разом із Windows</td><td>Застосунок запуститься, щойно ви ввійдете в систему, і чекатиме на ваші клавіші. Це звичайний ярлик в автозавантаженні, такий самий, який ви могли б покласти туди самі.</td></tr>" +
			"<tr><td>Перевіряти під час запуску</td><td>Один раз під час старту застосунок питає, чи не вийшла новіша версія. Більше в інтернет він не ходить, якщо не рахувати завантаження моделей. Вимкніть це, і про нові версії дізнаватиметеся самі.</td></tr>" +
			"<tr><td>Оновлення</td><td>Кнопка «Перевірити оновлення» перевіряє просто зараз. Якщо версія новіша, застосунок завантажить і встановить її поверх: налаштування, моделі та історія лишаться на місці.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Службове</p>" +
			"<p>Три кнопки на випадок, коли щось пішло не так.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Журнал роботи</td><td>Кнопка «Відкрити лог» відкриває файл, куди застосунок записує, що він робив: яка модель запустилася, скільки тривало розпізнавання, коли моделі вивантажувалися, де сталася помилка. Причина зазвичай написана словами, а не кодами. Файл не розростається — старе витісняється новим.</td></tr>" +
			"<tr><td>Перечитати config.json</td><td>Усі налаштування лежать в одному текстовому файлі поруч із застосунком. Якщо ви правили його вручну або принесли з іншого комп'ютера, ця кнопка підхопить зміни без перезапуску.</td></tr>" +
			"<tr><td>Скинути налаштування</td><td>Повертає все так, як було після встановлення. Завантажені моделі та історія залишаються на місці: стираються лише налаштування.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Сервер розпізнавання</p>" +
			"<p>Мовлення розбирає окрема маленька програма. Зазвичай вона лежить поруч із застосунком, запускається сама, і думати про неї вам не потрібно. Але її можна поставити й на інший комп'ютер: наприклад, на домашній, де потужна відеокарта, а диктувати з легкого ноутбука. Вибір робиться позначкою на картці.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"srccard on\"><h3 class=\"srchead\"><span class=\"hpick on\"></span>На цьому комп’ютері</h3><div class=\"sum\"><div class=\"sumrow\"><span class=\"sumk\">потоки CPU</span><span class=\"sumv\">4</span></div><div class=\"sumrow\"><span class=\"sumk\">автозапуск</span><span class=\"sumv\">увімкнено</span></div><div class=\"sumrow\"><span class=\"sumk\">порт</span><span class=\"sumv\">8910</span></div><div class=\"sumrow\"><span class=\"sumk\">файл</span><span class=\"sumv off\">whisper-server.exe поряд із застосунком</span></div></div><div class=\"acts\"><button type=\"button\" class=\"mini\" tabindex=\"-1\">Редагувати</button></div></div>" +
			"<div class=\"hcap\">вибрану картку підсвічено</div>" +
			"</div>" +
			"<p>Кнопка «Редагувати» відкриває вікно з чотирма налаштуваннями. Усі вони мають значення за замовчуванням, і майже завжди їх можна не чіпати.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Потоки CPU</td><td>Скільки ядер процесора віддати розпізнаванню. Що більше ядер, то швидше, але тільки до певної межі: далі виграшу немає, а інші програми починають пригальмовувати.</td></tr>" +
			"<tr><td>Запускати whisper-server автоматично</td><td>Застосунок сам запускає розпізнавач. Вимикати це варто лише в одному випадку: якщо ви запускаєте його вручну й не хочете, щоб застосунок утручався.</td></tr>" +
			"<tr><td>Порт</td><td>Номер, за яким застосунок спілкується з розпізнавачем усередині вашого ж комп'ютера. Ззовні його не видно. Змінювати його треба, лише якщо цей номер зайняла інша програма.</td></tr>" +
			"<tr><td>Шлях до whisper-server</td><td>Де лежить розпізнавач. Заповнюється сам. Вписувати свій шлях варто, лише якщо ви свідомо поклали його в інше місце: інакше після перенесення теки диктування перестане запускатися.</td></tr>" +
			"</table>" +
			"<p>Друга картка має одне налаштування: адресу комп'ютера в мережі, наприклад <code>http://192.168.1.50:8080</code>. Майте на увазі: у цьому варіанті записаний голос іде на ту машину, і за звичайною адресою він передається незашифрованим. Для домашньої мережі це нормально, а через інтернет так краще не працювати. Кнопка «Тест з'єднання» на цій картці перевіряє, чи відповідає той компʼютер.</p>" +
			"<div class=\"hbad\">Якщо вибрано «На іншому комп’ютері», а адресу не вписано, і при цьому вашу мову веде Whisper, диктування не працюватиме. Застосунок скаже про це червоною карткою на екрані «Стан», червоною позначкою біля вкладки «Система» і рядком унизу вікна.</div>" +
			"<p class=\"wh\" id=\"s-library\">Вкладка «Моделі»</p>" +
			"<p>Тут зібрано всі моделі програми: ті, що вже є на компʼютері, і ті, які можна скачати. На інших вкладках модель лише вибирають зі встановлених.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Встановлені моделі</td><td>Кожна модель — один рядок: назва, для чого вона зараз використовується, точність і швидкість, розмір. Модель, яка сидить у памʼяті, має плашку «у памʼяті» і значок вивантаження: у моделі розпізнавання він вивантажує розпізнавання, у моделі-редактора — лише її. Хрестик видаляє модель, але спершу застосунок питає, і питання каже, що буде далі. Модель, яка ніде не використовується, просто видаляється. Мови, які вела модель, переходять на модель «Автовизначення»; якщо її на компʼютері немає, питання попередить, що диктування цими мовами не працюватиме, доки ви її не завантажите. Якщо видаляється модель самого «Автовизначення», воно перейде на іншу встановлену модель, а якщо іншої немає — диктування не працюватиме, доки не завантажите нову. Невикористана модель показує плашку, яка веде туди, де її вмикають.</td></tr>" +
			"<tr><td>Моделі, які можна скачати</td><td>Моделі розпізнавання для диктування й субтитрів, моделі перекладу субтитрів і модель Horizon Punctuation Small, яка знаходить кінець речення для «Перекладати цілими реченнями». У моделі перекладу видно, скільки пам'яті відеокарти вона займає і чи вміщується у вашу; ту, що не вміщується, скачати не можна. Плашка «Умови використання» відкриває умови саме цієї моделі. Стрілка скачує модель, хрестик скасовує завантаження; скачана модель переїжджає в «Установлені моделі».</td></tr>" +
			"<tr><td>Пошук на Hugging Face</td><td>Моделі-редактори для постобробки. Введіть назву й натисніть Enter або лупу; хрестик очищає пошук. Скачана модель зʼявиться серед встановлених, а вмикають її на вкладці «Постобробка».</td></tr>" +
			"<tr><td>Своя модель</td><td>Якщо у вас є власна модель розпізнавання, покладіть її в папку моделей і перезапустіть застосунок — вона зʼявиться у списках для тих мов, які розуміє. Кнопка «Відкрити теку» відкриває папку моделей; там само показано, які файли потрібні для Whisper і для sherpa-onnx.</td></tr>" +
			"<tr><td>Вивантажувати моделі під час простою</td><td>Якщо вибраний час — 5, 10, 30 хвилин або годину — не було ні диктування, ні субтитрів, програма вивантажує з пам'яті всі завантажені моделі: розпізнавання і модель-редактор. Це те саме, що кнопка «Вивантажити» на «Стан»: наступне диктування записується одразу, модель тим часом завантажується, і текст з'являється на кілька секунд пізніше. Типово моделі не вивантажуються.</td></tr>" +
			"<tr><td>Перевірити встановлені моделі</td><td>Звіряє скачані файли з еталонними сумами. Знадобиться, якщо звʼязок обривався під час завантаження; пошкоджену модель треба видалити й скачати знову.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-mic\">Вкладка «Мікрофон»</p>" +
			"<p>Понад половина невдалих диктувань пов'язана не з моделлю й не з налаштуваннями, а з мікрофоном: застосунок слухає не той мікрофон, або вас майже не чути. На цій вкладці є все, щоб перевірити це за пів хвилини.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Мікрофон</td><td>Який пристрій слухати. Варіант «Системний за замовчуванням» означає «те саме, що вибрано в Windows». Це зручно, якщо ви то в навушниках, то без них: застосунок сам підлаштується під систему.</td></tr>" +
			"<tr><td>Оновити список</td><td>Знадобиться, якщо гарнітуру підключили вже після запуску застосунку: список перечитається.</td></tr>" +
			"<tr><td>Рівень сигналу</td><td>Живий індикатор. Скажіть щось, і стовпчики мають помітно рухатися. Не рухаються: мікрофон приглушено в Windows або вибрано не той.</td></tr>" +
			"<tr><td>Перевірити мікрофон</td><td>Три секунди запису й розбір простими словами: чи досить гучно, чи немає перевантаження (коли звук «хрипить» через надто близький мікрофон) і чи взагалі чути мовлення. Запускається кнопкою «Перевірка».</td></tr>" +
			"<tr><td>Звукові сигнали запису</td><td>Короткий звук на початку й наприкінці запису. Особливо корисно, якщо смужку ви вимкнули: тоді принаймні чути, що запис почався.</td></tr>" +
			"<tr><td>Сигнал</td><td>Який саме звук: голос Windows, дзвіночок, марімба та ще кілька. Кнопка поруч відтворює вибраний, щоб не вгадувати за назвою.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-hist\">Вкладка «Історія»</p>" +
			"<p>В історії зберігається список того, що ви наговорили. Лише текст: голос не зберігається ніде й ніколи. За замовчуванням історію вимкнено, і це свідомо: у диктування часто потрапляє особисте.</p>" +
			"<p>Увімкнути її варто, якщо ви хоч раз потрапляли в таку ситуацію: вставили текст не в те вікно, і він зник; треба повторити довгу фразу; хочеться знайти, що диктували вчора, і надіслати ще раз.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Скільки зберігати</label><span class=\"hnum\"><span class=\"hfld\">7</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span><span class=\"hfld\">днів</span></div>" +
			"<div class=\"hrow\"><label>Скільки записів зберігати</label><span class=\"hnum\"><span class=\"hfld\">200</span><span class=\"hspin\"><i>▲</i><i>▼</i></span></span></div>" +
			"<div class=\"hcap\">строк можна задати у хвилинах, годинах або днях, будь-яким числом</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Зберігати історію диктувань</td><td>Головний вимикач. Вимкнули, і нові записи більше не з'являються, а старі стираються.</td></tr>" +
			"<tr><td>Скільки зберігати</td><td>Через скільки часу запис зникне сам. Можна поставити п'ять хвилин, якщо історія потрібна лише на випадок «вставилося не туди», а можна тридцять днів.</td></tr>" +
			"<tr><td>Скільки записів зберігати</td><td>Друга межа, за кількістю. Працює разом із першою: що настане раніше, те й спрацює. Якщо стоїть «7 днів і не більше 50», п'ятдесят перший запис витіснить найстаріший, навіть якщо тиждень ще не минув.</td></tr>" +
			"<tr><td>Не записувати з цих програм</td><td>Список винятків. Усе, що ви диктуєте в ці вікна (банк, менеджер паролів, робочий чат), до історії не потрапить, а саме диктування працюватиме як звичайно. Програму можна вибрати зі списку відкритих вікон, не шукаючи назву файлу. Кнопка «Додати програму» відкриває вікно: назву програми можна вписати, наприклад keepass.exe, або вибрати серед тих, що зараз відкриті.</td></tr>" +
			"</table>" +
			"<p>З кожним записом можна зробити чотири речі. <b>Копіювати</b>: текст ляже в буфер обміну. <b>Вставити</b>: застосунок попросить показати, куди саме. Клацніть потрібне поле в будь-якій програмі, і текст з'явиться там. <b>Видалити</b>: прибирає один запис. <b>Знайти</b>: пошук іде і за текстом, і за назвою програми. Кнопка «Очистити» стирає все одразу, тому просить підтвердження.</p>" +
			"<p class=\"hdim\">Праворуч біля кожного запису написано, коли він зникне: «до 7 вер.», а в останній день цей напис стає жовтим.</p>" +
			"<p class=\"wh\" id=\"s-dict\">Вкладка «Керування і поведінка»</p>" +
			"<p>Як запускається диктування і як текст потрапляє в поле. Сюди заходять, коли щось працює не так, як хочеться: клавіші незручні, текст не вставляється, Enter натискається сам.</p>" +
			"<p class=\"hsub\">Клавіші</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Сполучення клавіш</td><td>Натисніть «Змінити…» і затисніть те, що вам зручно. Застосунок перехоплює це сполучення в усій системі, тому не беріть зайняте, наприклад Ctrl+C. Найрідше зайняті сполучення з клавішею Windows. Мова може мати і своє сполучення — його призначають на вкладці «Мови».</td></tr>" +
			"<tr><td>Режим</td><td>У режимі «утримання» запис іде, поки клавіші затиснуті: відпустили, і фраза пішла в роботу. У режимі «перемикач» перше натискання вмикає запис, а друге вимикає. Другий режим зручний для довгих монологів, коли рука втомлюється тримати клавіші.</td></tr>" +
			"<tr><td>Зупинка через тишу</td><td>Лише в режимі «перемикач». Коли ви вже щось сказали, пауза тієї довжини, що задана в «Пауза до зупинки, мс», сама завершує запис, ніби ви знову натиснули сполучення клавіш, а на смужці з'являється «Зупинено через тишу». До ваших перших слів запис не зупиниться, тож після натискання можна спокійно зібратися з думками; якщо ви нічого не скажете, запис усе одно завершить межа «Макс. запис, с». Якщо увімкнено «Enter після вставлення (автовідправлення)», пауза надішле повідомлення, тому виберіть довшу паузу.</td></tr>" +
			"<tr><td>Мін. запис, мс</td><td>Наскільки коротке натискання вважати випадковим. Зачепили клавіші на частку секунди, і застосунок промовчить, замість того щоб вставляти уривок слова.</td></tr>" +
			"<tr><td>Макс. запис, с</td><td>Страховка від забутої клавіші: запис обірветься сам і не писатиме в порожнечу пів години.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Як вставляється текст</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Enter після вставлення (автовідправлення)</td><td>Текст не просто вставиться, а одразу відправиться: повідомлення піде, пошук виконається. У месенджері це заощаджує рух, а в листі чи документі майже напевно заважатиме.</td></tr>" +
			"<tr><td>Відновлювати буфер обміну після вставлення</td><td>Вставлення йде через буфер обміну, і застосунок кладе назад те, що там лежало: картинку, файл, скопійований шматок тексту. Залиште ввімкненим, якщо часто щось копіюєте й не хочете це втрачати.</td></tr>" +
			"<tr><td>Посимвольне введення (для полів без вставлення)</td><td>Замість вставлення одним шматком застосунок набере текст, ніби ви друкуєте. Це повільніше, зате рятує там, де вставлення з буфера заборонене: у деяких банківських формах, терміналах, старих програмах.</td></tr>" +
			"<tr><td>Затримка перед вставкою</td><td>Невелика пауза, перш ніж віддати текст вікну. Потрібна рідко: буває, що програма не встигає прийняти текст, і початок фрази губиться.</td></tr>" +
			"</table>" +
			"<p class=\"hsub\">Смужка на екрані</p>" +
			"<p>Тут вирішується, чи показувати її взагалі і де саме.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Показувати смужку</td><td>Вимкніть, якщо вона заважає або вам досить звукових сигналів.</td></tr>" +
			"<tr><td>Де показувати смужку</td><td>Схема екрана з дев'ятьма місцями: клацніть той кут, де смужка не заважатиме.</td></tr>" +
			"<tr><td>Біля курсора</td><td>Смужка з'являється поруч із місцем, куди ви диктуєте. Якщо програма не повідомляє, де курсор, то поруч із вказівником миші.</td></tr>" +
			"<tr><td>Своє місце</td><td>Смужку можна просто перетягнути мишею, і вона запам'ятає це місце.</td></tr>" +
			"<tr><td>Екран</td><td>На якому моніторі її показувати, якщо їх кілька.</td></tr>" +
			"<tr><td>Показувати розпізнаний текст</td><td>Після вставлення на смужці видно саму фразу, а не кількість символів. Зручно для перевірки, але фразу побачить кожен, хто дивиться на ваш екран.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-models\">Вкладка «Мови»</p>" +
			"<p>Тут ви кажете, якою мовою диктуватимете, а застосунок вирішує, чим це розпізнавати. Моделей кілька: одні швидкі, інші точні, а треті знають рідкісні мови.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Мова вихідного мовлення</td><td>Мова, якою ви говорите. Якщо мов кілька, поставте «Автовизначення»: модель розбереться сама, хоча трохи повільніше й трохи менш точно, ніж коли мову названо прямо.</td></tr>" +
			"<tr><td>Яка модель якій мові</td><td>Клацніть мову, і розгорнеться список встановлених моделей, які її знають, з оцінкою швидкості й точності та потрібною памʼяттю. Якщо рекомендовану модель ще не скачано, вона стоїть останньою: увімкніть її, і застосунок запропонує її скачати. Інші моделі скачують на вкладці «Моделі». Так одна мова може лишити собі швидку модель, а інша отримати точну. Окремий рядок «Автовизначення» спільний: його модель обслуговує всі мови, яким не вибрано власної, і в списку вони сірі. Вона ж визначає, якою мовою говорять, коли мову вихідного мовлення не задано.</td></tr>" +
			"<tr><td>Своє сполучення</td><td>Усередині розгорнутої мови є місце для її власного сполучення клавіш. Утримуйте його — і диктування йде цією мовою з її моделлю, замінами й правилами, хоч би що стояло в мові вихідного мовлення; основне сполучення й далі використовує мову, вибрану вище. Так англійську диктують одним сполученням, а рідну мову іншим, не заходячи в налаштування. Поки триває запис, смужка показує код мови. Сполучення не може повторювати основне або сполучення іншої мови.</td></tr>" +
			"</table>" +
			"<div class=\"hshot\">" +
			"<div class=\"hrow\"><label>Російська<span class=\"hs\">GigaAM v3 · точність 5 з 5 · швидкість 5 з 5 · 232 МБ</span></label><span class=\"hchip\"><i></i>активна</span></div>" +
			"<div class=\"hrow\"><label>Англійська<span class=\"hs\">як автовизначення · Nemotron 3.5</span></label><button class=\"hbtn\">Підібрати</button></div>" +
			"<div class=\"hcap\">видно, яка модель веде мову і чого це коштує за швидкістю та місцем на диску</div>" +
			"</div>" +
			"<p class=\"hsub\">Переклад</p>" +
			"<p>Деякі моделі вміють не просто розшифрувати мовлення, а одразу його перекласти: ви говорите однією мовою, а в поле потрапляє текст іншою. Перекладає Whisper: на англійську своїм штатним завданням перекладу, на інші мови завдяки тому, що мову результату йому називають як мову мовлення; на далеких парах мов якість нерівна. Якщо вибрана модель перекладати не вміє, поруч із перемикачем з'явиться помаранчевий рядок: якщо Whisper встановлено, смужка запропонує перекласти ним, інакше текст залишиться мовою вихідного мовлення.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Змінити мову текстового виводу</td><td>Вмикає переклад.</td></tr>" +
			"<tr><td>Мова текстового виводу за замовчуванням</td><td>На яку мову перекладати, якщо ви не вибрали іншу просто під час диктування.</td></tr>" +
			"<tr><td>Питати мову текстового виводу</td><td>Можна не питати й завжди перекладати на мову за замовчуванням. Можна питати щоразу: після диктування на смужці з'являться кнопки з мовами. А можна питати з таймаутом: ті самі кнопки, але якщо ви не встигли натиснути, буде взято мову за замовчуванням. Рядок «Таймаут, с» — скільки секунд смужка чекає вибору, перш ніж узяти мову за замовчуванням.</td></tr>" +
			"<tr><td>Мови в діалозі</td><td>Які мови показувати цими кнопками. Залиште дві-три, якими справді користуєтеся, інакше вибирати буде довше, ніж говорити.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-rules\">Вкладка «Правила»</p>" +
			"<p>Три списки, які правлять текст автоматично, ще до того, як він потрапить у вікно. Усі три необов'язкові: без них застосунок чудово працює.</p>" +
			"<p class=\"hsub\">Розділові знаки й великі літери</p>" +
			"<p>Звідки в тексті беруться крапки, коми й великі літери. Варіантів три: <b>від моделі</b> (як модель почула, так і розставила; швидко і зазвичай достатньо), <b>від моделі-редактора</b> (знаки ставить друга модель; акуратніше, але кожне диктування стає на кілька секунд довшим) і <b>прибирати</b> (текст іде суцільним рядком без знаків; це потрібно рідко, наприклад для рядка пошуку).</p>" +
			"<p class=\"hsub\">Словник</p>" +
			"<p>Список слів, яких модель зазвичай не знає: прізвища, назви компаній, професійні терміни. Це не наказ «пиши так», а підказка: почувши щось схоже, модель охочіше вибере ваш варіант.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"hchips\"><span class=\"hchip\">GitHub</span><span class=\"hchip\">Docker</span><span class=\"hchip\">Kubernetes</span><span class=\"hchip\">HoldToType</span></div>" +
			"<div class=\"hcap\">слова додаються по одному й живуть окремими картками</div>" +
			"</div>" +
			"<p class=\"hdim\">Словник читають лише моделі Whisper. Nemotron, Parakeet, GigaAM та інші моделі підказок не приймають узагалі: для них інструмент — список замін нижче. Стандартний набір слів змінюється разом із мовою, доки ви не впишете свій.</p>" +
			"<p class=\"hsub\">Заміни після розпізнавання</p>" +
			"<p>Теж список слів, але працює він інакше: це вже не підказка, а гарантія. Те, що трапилося ліворуч, стане тим, що праворуч. Кожна заміна має три перемикачі: <b>Лише цілі слова</b> (тоді «код» не зачепить «кодування», і зазвичай саме це й потрібно), <b>Враховувати регістр</b> (тоді «Надія» і «надія» вважаються різними словами) і <b>Мова правила</b> (заміна спрацює лише тоді, коли ви диктуєте цією мовою).</p>" +
			"<p class=\"hsub\">Голосові команди</p>" +
			"<p>Фрази, які не потрапляють у текст, а виконують дію. Перенесення рядка, новий абзац і своя команда знаходяться цілими словами в будь-якому місці фрази. Скасування й команди оформлення працюють лише в кінці диктування, стирання — лише якщо сказати його окремо. Команда оформлення, сказана окремо, застосовується до наступного диктування, і смужка показує «Наступна фраза: …».</p>" +
			"<ul>" +
			"<li><b>«новий рядок»</b>: перейти на новий рядок;</li>" +
			"<li><b>«новий абзац»</b>: залишити порожній рядок між абзацами;</li>" +
			"<li><b>«скасувати»</b>: викинути фразу й нічого не вставляти;</li>" +
			"<li><b>«видали це»</b>: стерти те, що програма вставила останнім;</li>" +
			"<li><b>«як заголовок»</b>: поставити перед фразою знак, типово #, а після неї порожній рядок;</li>" +
			"<li><b>«як список»</b>: розбити фразу за комами, крапками з комою й сполучником «і» на рядки з дефісом на початку;</li>" +
			"<li><b>«з великої літери»</b>: почати фразу з великої літери;</li>" +
			"<li><b>«в лапках»</b>: взяти фразу в лапки;</li>" +
			"<li><b>«без крапки»</b>: прибрати крапку в кінці;</li>" +
			"<li><b>своя команда</b>: вставити заготовку, наприклад підпис, адресу чи типову відповідь.</li>" +
			"</ul>" +
			"<p>Стирання прибирає лише те, що останнім вставила сама програма, і лише якщо відтоді нічого не друкували й не клацали, вікно те саме, у тексті не було перенесень рядків, його не надіслано через Enter і минуло не більше п'яти хвилин. Текст, який уже був у вікні, не зачіпається ніколи.</p>" +
			"<p class=\"hdim\">Кнопка «Додати слово» відкриває поле, куди можна вписати одразу кілька слів через кому; слова, що вже є в словнику, пропускаються. «Додати заміну» відкриває вікно, де пишуть, що чується і що має вийти, і вибирають три перемикачі. «Додати команду» відкриває вікно з фразою, дією зі списку і, для власної команди, текстом, який вона вставить.</p>" +
			"<p class=\"wh\" id=\"s-post\">Вкладка «Постобробка»</p>" +
			"<p>Постобробку виконує друга модель: вона переписує розпізнаний текст за вашою вказівкою. Наприклад: «прибери слова-паразити й повтори», «зроби з цього діловий лист», «оформи це списком». Вказівку пишуть звичайними словами, і називається вона промптом.</p>" +
			"<p>За замовчуванням постобробку вимкнено, і ось чому: це єдиний крок, який помітно сповільнює диктування. Замість секунди-двох вставлення забере кілька секунд, а на слабкій машині й цілий десяток.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Увімкнути постобробку</td><td>Головний вимикач. Поки його вимкнено, решта на вкладці не працює, і текст вставляється таким, яким його розпізнали.</td></tr>" +
			"<tr><td>Модель · Локальна</td><td>Редактор, який працює на вашому комп'ютері. Нікуди нічого не йде, але потрібна пам'ять: такі моделі важать від гігабайта. Модель вибирають зі списку встановлених; знайти й скачати іншу або видалити непотрібну можна на вкладці «Моделі».</td></tr>" +
			"<tr><td>Модель · Зовнішній сервер</td><td>Замість власної моделі текст надсилається в чужий сервіс: OpenAI, Groq або ваш власний сервер. Це швидше й розумніше, але текст покидає комп'ютер. Ключ доступу зберігається зашифрованим, а кнопка «Тест з'єднання» перевіряє, що адреса й ключ робочі. Кнопка «Налаштувати» відкриває вікно з адресою, моделлю і ключем, а «Очистити» стирає їх.</td></tr>" +
			"<tr><td>Промпти</td><td>Ваші вказівки редакторові. Позначені застосовуються по черзі, згори вниз: спершу, скажімо, очищення тексту, потім діловий стиль. Якщо нічого не позначено, постобробка нічого не робить, і застосунок попередить про це жовтим рядком. Кнопка «Додати» відкриває вікно, де пишуть назву нового промпту і його текст.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Голос на зовнішній сервер не йде ніколи, тільки розпізнаний текст. Але текст таки йде, тож вмикайте це свідомо.</div>" +
			"<p>Кожен промпт має <b>назву</b> (під нею його видно на смужці під час роботи), <b>текст вказівки</b> звичайними словами, необов'язкове <b>власне сполучення клавіш</b> (диктування з ним прожене фразу лише через цей промпт, оминаючи решту) і <b>перевірку</b>: поле, де можна вписати фразу й подивитися, що вийде, нічого не диктуючи.</p>" +
			"<p class=\"wh\" id=\"s-subs\">Вкладка «Субтитри й переклад»</p>" +
			"<p>Субтитри записують те, що звучить на комп'ютері, — дзвінок, відео, лекцію — і показують слова в невеликому вікні поверх інших вікон. Це те саме розпізнавання, що й для диктування, тільки звук береться з динаміків, а не з мікрофона, і диктування працює, поки йдуть субтитри. Звуки самого застосунку не записуються.</p>" +
			"<div class=\"hshot\">" +
			"<div class=\"lays\"><div class=\"srccard lay on\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"188.50\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"91.83\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"2.92\" y=\"38.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"116.50\" y=\"36.50\" width=\"18\" height=\"4\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick on\"></span>у два рядки</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"107.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"30.35\" width=\"77.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"40.83\" width=\"97.99\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"4.67\" y=\"51.30\" width=\"58.33\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--dim)\"/><rect x=\"130.67\" y=\"19.87\" width=\"92.53\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"30.35\" width=\"108.72\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"40.83\" width=\"69.40\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"130.67\" y=\"51.30\" width=\"83.28\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"126.00\" y=\"15.00\" width=\"1.00\" height=\"42.08\" style=\"fill:var(--line)\"/><rect x=\"124.50\" y=\"28.59\" width=\"4\" height=\"18\" rx=\"2\" style=\"fill:var(--bg);stroke:var(--dim);stroke-width:1\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>у дві колонки</span></div><div class=\"srccard lay\"><svg class=\"laythumb\" width=\"251\" height=\"60\" viewBox=\"0 0 251 60\" aria-hidden=\"true\"><rect x=\"0.5\" y=\"0.50\" width=\"250\" height=\"59.00\" rx=\"2.33\" style=\"fill:var(--bg);stroke:var(--line)\"/><circle cx=\"7.30\" cy=\"7.59\" r=\"2.4\" style=\"fill:var(--ok)\"/><path d=\"M242.67 5.39L247.07 9.79M247.07 5.39L242.67 9.79\" style=\"stroke:var(--dim);stroke-width:1;fill:none\"/><rect x=\"2.92\" y=\"15.00\" width=\"245.16\" height=\"1.00\" style=\"fill:var(--line)\"/><rect x=\"4.67\" y=\"19.87\" width=\"217.49\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"30.35\" width=\"174.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"40.83\" width=\"203.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/><rect x=\"4.67\" y=\"51.30\" width=\"145.00\" height=\"4.00\" rx=\"2.00\" style=\"fill:var(--green)\"/></svg><span class=\"srchead\"><span class=\"hpick\"></span>лише переклад</span></div></div>" +
			"<div class=\"hcap\">вікно субтитрів із перекладом: у два рядки, у дві колонки і лише переклад</div>" +
			"</div>" +
			"<table class=\"hopt\">" +
			"<tr><td>Запустити субтитри</td><td>Запускає і зупиняє їх. Рядок поруч каже, що відбувається: вимкнено, завантажується модель, триває прослуховування або розпізнавання перезапускається. Те саме роблять меню в треї, власне сполучення клавіш і хрестик на вікні.</td></tr>" +
			"<tr><td>Сполучення клавіш</td><td>Запускає і зупиняє субтитри з будь-якого вікна. Диктування воно не починає і не може повторювати інше сполучення.</td></tr>" +
			"<tr><td>Що слухати</td><td>«Увесь звук комп'ютера» — субтитри чують усе, що відтворює комп'ютер, як і раніше. «Вибрані програми» — лише програми, які ви ввімкнете в списку «Програми зі звуком», наприклад дзвінок без музики й сповіщень. У списку програми, у яких зараз є звук, і вибрані раніше, навіть якщо вони не запущені; у кожної її значок, стан — «відтворює звук», «мовчить» або «не запущена» — і смужка рівня: яскрава в увімкнених, тьмяна в тих, що звучать, але субтитрам не чутні. Увімкнути можна одразу кілька програм, «Оновити» перечитує список. Програма вибирається цілком, з усіма своїми процесами, тож окрему вкладку браузера не відділити. Програма, запущена з вибраної, може бути чутна разом із нею: Windows віддає звук програми разом зі звуком програм, які вона запустила. Якщо жодна ввімкнена програма не відтворює звук і мікрофон вимкнено, субтитри чекають і кажуть про це, а не переходять самі на весь звук; програми, які почали чи перестали звучати, підхоплюються без перезапуску. Якщо Windows не вміє віддавати звук окремої програми, ця картка недоступна й субтитри слухають увесь звук.</td></tr>" +
			"<tr><td>Чути й мій мікрофон</td><td>Додає до вибраного звуку мікрофон, вибраний для диктування; саме диктування працює як завжди. Ваше мовлення йде туди ж, куди й решта субтитрів: у вікно субтитрів, у переклад — зокрема на зовнішній сервер перекладу, якщо вибрано його, — і в розшифровку, якщо вона зберігається. Потрібні навушники, інакше мікрофон почує співрозмовників удруге. Якщо мікрофон не відкрився, субтитри йдуть без нього, а журнал пише чому. Поки мікрофон чутно, субтитри не чекають на мовчазні програми: рядок під їхнім заголовком каже, що слухають мікрофон, а вибрані програми поки мовчать.</td></tr>" +
			"<tr><td>Мова мовлення</td><td>Мова того, що ви слухаєте, окремо від мови диктування. Модель — та, яку цій мові дано на вкладці «Мови». Потокова модель пише слова під час мовлення, решта — кожну фразу після її кінця. Моделі Whisper на процесорі потрібно багато секунд на фразу, і її текст сильно відстає від мовлення; фрази, що накопичилися, йдуть до неї разом і виходять одним рядком. Якщо модель цієї мови не встановлена або сильно відставатиме, поруч зʼявляється кнопка «Відкрити «Мови»».</td></tr>" +
			"<tr><td>Переклад</td><td>Перемикач у заголовку вмикає переклад, «Мова перекладу» обирає мову. З перекладом вікно ділиться на дві частини: угорі тьмянішим кольором те, що було сказано, унизу переклад; межу між ними можна тягти мишею, а «Рядків тексту» тоді рахується для кожної частини. Заголовок вікна каже «Переклад» і мови, наприклад EN → RU. Мовлення ріжеться на фрази просто на ходу, і кожна фраза одразу йде на переклад; перекладач отримує разом із нею попередні фрази, тож речення, розрізане на частини, перекладається зв'язно. Фраза, яку не вдалося перекласти, показується так, як її почуто. Якщо переклад увімкнено, але перекладати нічим, під заголовком «Переклад» з'являється рядок, який каже чому, — це єдине місце на вкладці, де сказано, що вікно показує текст без перекладу. Переклад зберігається окремим файлом поруч із розшифровкою. Перекладача обирають у блоці «Перекладач» нижче, однією з трьох карток; сама програма його не змінює.</td></tr>" +
			"<tr><td>Перекладати цілими реченнями</td><td>Ріже мовлення для перекладу не за паузами, а за кінцями речень: невелика модель пунктуації на процесорі за змістом знаходить, де закінчилося речення, і перекладач отримує його цілим, тому переклад надходить трохи пізніше. Якщо речення триває довше ніж вісім секунд, «Якісний» перекладач і зовнішній сервер спершу показують чернетку перекладу вже сказаного, а коли речення закінчиться, її замінює переклад усього речення; у розшифровку потрапляє лише він. Для цього потрібна модель Horizon Punctuation Small, 289 МБ. Поки її немає, у рядку написано «Моделі для цього ще немає.» і є кнопка, яка скачує модель і після завантаження сама вмикає налаштування; під час завантаження видно відсотки й хрестик, який його скасовує. Видаляють модель на вкладці «Моделі». Без моделі або якщо вона перестала відповідати, мовлення ріжеться за паузами, як раніше.</td></tr>" +
			"<tr><td>Якісний</td><td>Модель перекладу на відеокарті: перекладає найкраще, фраза за фразою, за мить після мовлення. Тему розмови та її терміни перекладач визначає сам — за тим, що вже прозвучало, — і перекладає терміни однаково всю розмову. Під цим у картці — завантажені моделі перекладу, такими ж картками, як моделі на вкладці «Мови»: назва, шкали точності та швидкості, скільки пам'яті відеокарти потрібно і скільки модель займає на диску. Перекладає та, в якої увімкнений перемикач; щоб змінити модель, увімкніть іншу. Рекомендуємо Gemma 4 E4B: вона точніша з термінами. Модель, яка не вміщується у відеокарту або ще завантажується, обрати не можна: у її картці сказано чому або видно відсотки і хрестик, що скасовує завантаження. Власний файл .gguf з теки models теж є у списку, але він не перевірений, і переклад із ним може не вийти. Інші моделі завантажують і видаляють на вкладці «Моделі», туди веде плашка під списком. Якщо моделей ще немає, картка пропонує завантажити рекомендовану, а якщо вона не вміститься у вашу відеокарту — пише чому і завантажити не пропонує. Модель завантажується на відеокарту, коли починаються субтитри, і йде з неї, коли вони закінчуються; якщо змінити модель посеред субтитрів, завантажиться нова, а фрази на неї зачекають.</td></tr>" +
			"<tr><td>Швидкий</td><td>Легкий рушій перекладу на процесорі: фраза займає соті частки секунди, а переклад дослівніший, ніж у моделі. Йому потрібні мовні пакети, приблизно по 35 МБ. Рядок «мовні пакети» показує додані пари, наприклад English → Русский; «Додати пакет» відкриває список пар на поточну мову перекладу з розміром того, що ще треба завантажити, і клацання по парі починає завантаження. Пакети є лише з англійською, тож інші пари перекладаються у два кроки, через англійську, і їм потрібні обидва пакети; спільний пакет завантажується один раз. Хрестик біля пари скасовує завантаження або, другим клацанням, видаляє пару разом із пакетами, які не потрібні іншим парам. Коли мова мовлення визначається автоматично, її впізнають за першими словами, і перекладається мовлення, для якого є пакет.</td></tr>" +
			"<tr><td>Зовнішній сервер</td><td>Той самий сервер, що на вкладці «Постобробка»: OpenAI, Groq, власний vLLM — будь-що із сумісним API. Він налаштовується й перевіряється в цій картці так само, як там, і зміну в одному місці видно в іншому; налаштування тут не вмикає сервер для постобробки. Кожна завершена фраза субтитрів надсилається на цей сервер, звук не виходить ніколи. Кнопки «Тест з'єднання», «Очистити» і «Налаштувати» працюють так само, як на вкладці «Постобробка».</td></tr>" +
			"<tr><td>Вікно субтитрів</td><td>Де воно стоїть, якого воно розміру і наскільки великі літери. «Розташування» ставить дві частини вікна з перекладом одну над одною — «у два рядки» — або поруч, «у дві колонки»: ліворуч почуте, праворуч переклад; межу між колонками теж можна тягнути мишею, а кожна колонка займає всю висоту вікна, тому рядків у ній удвічі більше. Без перекладу картки ні на що не впливають. Третя картка, «лише переклад», прибирає почуте: вікно не ділиться, у ньому лише переклад, а розшифровка пишеться як раніше. «Розмір тексту» обирають однією з трьох плиток із літерами; поруч написано, який розмір обрано. Місце вибирається на картинці екрана так само, як для смужки диктування: клацання по одному з дев'яти місць ставить вікно туди, а зі «Своїм місцем» його можна поставити будь-де, перетягнувши позначку на картинці або саме вікно; за кількох моніторів можна вибрати екран. Розмір змінюється мишею за краї й кути вікна; висота стає на цілу кількість рядків, а ширина й кількість рядків запам'ятовуються для кожної роздільності екрана. «Рядків тексту» діє там, де розмір ще не задано, а «Повернути розмір» забуває задані. Коліщатко миші над вікном гортає текст назад по три рядки; поки ви читаєте старіше, новий текст його не зсуває, а позначка «до останнього ↓» у заголовку повертає до поточного мовлення. На вкладці це рядки: «Розмір вікна» — розмір і його скидання, «Своє місце» — місце будь-де, «Де показувати вікно» — місце на картинці екрана, «Екран» — монітор.</td></tr>" +
			"<tr><td>Зберігати розшифровку</td><td>Кожен запуск пише текстовий файл у теку transcripts поруч із програмою: перший рядок із датою, мовою і моделлю, далі кожен готовий рядок із часом, коли він почався. Поки перший рядок не готовий, нічого не пишеться. Коли переклад увімкнено, у назві розшифровки стоять original і код мови мовлення, а поруч з'являється другий файл, із translation і кодом мови перекладу, наприклад 2026-11-12_10-18-29_original_EN.txt і 2026-11-12_10-18-29_translation_RU.txt. Рядок «Тека розшифровок» показує, де вони лежать, а кнопка «Відкрити теку» відкриває цю папку.</td></tr>" +
			"</table>" +
			"<div class=\"hwarn\">Співрозмовники мають знати, що їхнє мовлення записується текстом.</div>" +
			"<p class=\"wh\" id=\"s-meet\">Вкладка «Підсумки»</p>" +
			"<p>Зустріч — це розмова, яку субтитри зберегли у файл: дзвінок, лекція або відео, довше за хвилину. Вкладка показує їх усі, від нових до старих, і пошук біля заголовка списку шукає не тільки в підсумках, а й у самих розмовах. Натисніть на картку, і зустріч відкриється; стрілка ліворуч від назви, Esc або натискання на «Підсумки» в меню повертають до списку.</p>" +
			"<p>Для будь-якої зустрічі можна отримати підсумок: що обговорили, що вирішили й що треба зробити. Налаштування підсумку стоять під списком, у блоці «Підсумок».</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Зробити підсумок</td><td>Кнопка на картці зустрічі та всередині неї. Якщо моделі ще немає, програма запитає, чи завантажити її, і напише підсумок, коли модель буде готова. Кілька зустрічей стають у чергу, хрестик поруч із ходом роботи зупиняє її.</td></tr>" +
			"<tr><td>Робити підсумок одразу після зустрічі</td><td>Коли ви зупиняєте субтитри, підсумок пишеться сам, якщо розмова тривала понад п'ять хвилин. Вимкнено, доки ви не ввімкнете.</td></tr>" +
			"<tr><td>Мова підсумку</td><td>Якою мовою писати, хоч би якою говорили. Уже готові підсумки від цього не змінюються.</td></tr>" +
			"<tr><td>Коротко · Вирішили · Зробити · Питання без відповіді · Про що говорили</td><td>Розділи підсумку; порожніх розділів немає. Ліворуч від пункту — час, коли про це говорили: натисніть на пункт, і в розмові відкриється це місце.</td></tr>" +
			"<tr><td>Розмова</td><td>Увесь текст зустрічі з часом. Якщо субтитри перекладалися, перемикач показує переклад або оригінал. Стрілка поруч — «Відкрити файл розшифровки».</td></tr>" +
			"<tr><td>Скопіювати</td><td>Кладе підсумок текстом у буфер обміну, щоб вставити його в лист або чат.</td></tr>" +
			"<tr><td>Зробити заново</td><td>Пише підсумок ще раз і замінює попередній.</td></tr>" +
			"<tr><td>Видалити зустріч</td><td>Прибирає розшифровку, переклад і підсумок у кошик Windows. На флешці й на мережевому диску кошика немає, там файли видаляються назавжди, і запитання про це попереджає.</td></tr>" +
			"</table>" +
			"<p>Підсумок може помилятися: модель плутає, хто що запропонував і що вирішили наприкінці. Тому біля пунктів стоїть час — важливе перевіряйте за розмовою. Хто говорить, програма не знає: виконавець біля завдання стоїть, лише коли ім'я прозвучало вголос.</p>" +
			"<p>Підсумок пише модель Gemma 4 E4B на вашій відеокарті, потрібні 4 ГБ її пам'яті. Без такої карти зустрічі все одно відкриваються, шукаються й видаляються, тільки підсумків немає. Якщо субтитри перекладає ваш сервер, підсумок пише він: відеокарта не потрібна, але текст розмови надсилається на нього. Субтитри важливіші: поки їм потрібна відеокарта, підсумок чекає, а розпочатий поступається місцем і потім пишеться спочатку.</p>" +
			"<p>Готовий підсумок — текстовий файл у теці transcripts поруч із розшифровкою, зі словом summary в назві.</p>" +
			"<p class=\"wh\" id=\"s-stats\">Вкладка «Статистика»</p>" +
			"<p>Скільки ви надиктували і скільки часу це заощадило. Програма зберігає лише числа за днями: диктування, слова, секунди мовлення, мови, програми, моделі та час субтитрів; тексту диктувань тут немає. Статистика ведеться завжди, навіть коли історію вимкнено. Слова, надиктовані в програми зі списку «Не записувати з цих програм» на вкладці «Історія», враховуються, але потрапляють до «Інші», а не під назвою програми.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Підсумки</td><td>Період обирається кнопками «Тиждень», «Місяць», «Квартал», «Пів року» і «Рік» — останні 7, 30, 90, 180 і 365 днів до сьогодні, — «Увесь час» і «Свій період»; поруч написано його дати. Для свого періоду з'являються поля «з» і «по»: клацання відкриває календар, вибрати можна будь-який день від першого дня статистики до сьогодні, а якщо початок опиниться пізніше за кінець, програма поміняє їх місцями. Вибір спільний із карткою на вкладці «Стан» і запам'ятовується. Три числа: скільки було диктувань, скільки в них слів і скільки хвилин ви говорили. «Заощаджено» — скільки зайняв би набір цих слів мінус скільки ви говорили, у цілих хвилинах; рядок поруч показує обидві частини.</td></tr>" +
			"<tr><td>Якщо друкувати</td><td>Ваша швидкість набору, від 10 до 150 слів на хвилину, типово 40. Від неї залежить лише «Заощаджено» на цій вкладці та на «Стан». Якщо набір виходить не довшим за мовлення, заощаджено 0, і рядок так і скаже.</td></tr>" +
			"<tr><td>По днях</td><td>Стовпчики слів за період: до 31 дня — по днях, до пів року — по тижнях із понеділка по неділю, довше і за весь час — по місяцях; назва блоку каже, що зараз на стовпчиках. Поточний день, тиждень або місяць виділено. Наведіть на стовпчик, щоб побачити дати й число.</td></tr>" +
			"<tr><td>Мови</td><td>Якими мовами ви диктували: частка слів і скільки їх. Коли мова визначається автоматично, програма впізнає її за словами самого диктування, а якщо не впізнала, пише «Автовизначення».</td></tr>" +
			"<tr><td>Програми</td><td>Куди вставлявся текст: п'ять програм із найбільшою часткою слів, під назвою, яку дає собі сама програма, наприклад Google Chrome, а решта — рядком «Інші».</td></tr>" +
			"<tr><td>Швидкість</td><td>Скільки в середньому минає від того, як ви відпустили клавіші, до вставлення тексту, окремо для кожної моделі розпізнавання, і скільки диктувань вона розпізнала.</td></tr>" +
			"<tr><td>Субтитри</td><td>Скільки часу субтитри слухали звук і скільки з нього перекладали, а нижче — переклад за парами мов. Блок з'являється, якщо за період субтитри були.</td></tr>" +
			"<tr><td>Скинути статистику</td><td>Стирає всі числа за всі дні. Перед цим програма просить підтвердження.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\">До першого диктування вкладка показує, що тут з'явиться, і сполучення клавіш, яким диктувати.</p>" +
			"<p class=\"wh\" id=\"s-about\">«Про програму» і «Контакти»</p>" +
			"<p>На вкладці «Про програму» є коротка розповідь про те, що це таке і як воно влаштоване, а також список усіх сторонніх бібліотек, з яких зібрано застосунок, з їхніми ліцензіями. Назви клікабельні й ведуть на сторінки цих проєктів. Там же є посилання на репозиторій, де лежать вихідний код і всі версії.</p>" +
			"<p>Вкладка «Контакти» містить три картки: пошта, репозиторій і сторінка для помилок та ідей. У кожній сказано, для чого вона, і написано адресу — її можна виділити й скопіювати. Унизу одна кнопка: «Написати» відкриє вашу поштову програму з уже заповненим одержувачем, «Відкрити» — репозиторій у браузері, «Повідомити» — сторінку помилок та ідей. Значок поруч з адресою пошти копіює адресу.</p>" +
			"<p class=\"wh\" id=\"s-files\">Що лежить у теці застосунку</p>" +
			"<p>Застосунок портативний: усе його господарство лежить в одній теці й більше нікуди не розповзається.</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>config.json</td><td>Усі ваші налаштування одним текстовим файлом. Його можна скопіювати на інший комп'ютер, щоб не налаштовувати все наново.</td></tr>" +
			"<tr><td>holdtotype.log</td><td>Журнал роботи. Перше місце, куди варто зазирнути, якщо застосунок поводиться дивно.</td></tr>" +
			"<tr><td>holdtotype-history.json</td><td>Історія диктувань, якщо ви її ввімкнули. Звичайний текст: за бажання файл можна просто видалити.</td></tr>" +
			"<tr><td>holdtotype-stats.json</td><td>Статистика: числа за днями, без тексту; видаліть файл, щоб почати заново.</td></tr>" +
			"<tr><td>models</td><td>Папка із завантаженими моделями — найважча частина, кілька гігабайтів: моделі розпізнавання, моделі-редактори, модель перекладу субтитрів, а в папці models/fast — мовні пакети «Швидкого» перекладача. Її теж можна перенести на інший компʼютер, щоб не завантажувати заново.</td></tr>" +
			"<tr><td>transcripts</td><td>Розшифровки субтитрів, по текстовому файлу на запуск, переклади до них, коли переклад увімкнено, і підсумки зустрічей, зі словом summary в назві. Це ваші документи: програма видалення стирає їх, тільки якщо ви попросите видалити й налаштування з даними.</td></tr>" +
			"<tr><td>whisper-server, sherpa-server, llama-server, fast-translator</td><td>Маленькі програми, які запускають моделі: whisper-server і sherpa-server із sherpa-online-server — розпізнавання, llama-server — модель-редактор, llama-server-gpu — модель перекладу на відеокарті, fast-translator — «Швидкий» перекладач. Без них модель — просто файл, читати його нічим.</td></tr>" +
			"</table>" +
			"<p class=\"wh\" id=\"s-privacy\">Що йде в інтернет, а що ні</p>" +
			"<ul>" +
			"<li><b>Голос</b> не зберігається й не надсилається, якщо ви самі не ввімкнули розпізнавання на іншому комп'ютері.</li>" +
			"<li><b>Субтитри</b> розпізнаються тут же, як диктування, а розшифровка лишається в теці transcripts; при розпізнаванні на іншому комп'ютері фрази йдуть на той сервер; під час перекладу зовнішнім сервером на нього йде кожна завершена фраза.</li>" +
			"<li><b>Текст</b> не покидає машину, якщо ви самі не ввімкнули зовнішній сервер постобробки.</li>" +
			"<li><b>Історія</b> лежить файлом поруч із застосунком і очищується за строком, який ви задали.</li>" +
			"<li><b>Мережа</b> потрібна, щоб завантажити модель, модель перекладу чи мовний пакет, шукати моделі на Hugging Face і перевірити оновлення. Перевірку можна вимкнути.</li>" +
			"<li><b>Ключ</b> від зовнішнього сервісу зберігається зашифрованим засобами Windows і ніколи не потрапляє в журнал.</li>" +
			"</ul>" +
			"<p class=\"wh\" id=\"s-trouble\">Якщо щось пішло не так</p>" +
			"<table class=\"hopt\">" +
			"<tr><td>Текст не з'являється в полі</td><td>Програма не приймає вставлення з буфера. Увімкніть «Посимвольне введення (для полів без вставлення)» на вкладці «Керування і поведінка» або додайте невелику затримку перед вставкою.</td></tr>" +
			"<tr><td>Диктування не запускається</td><td>Сполучення клавіш зайняте іншою програмою. Задайте інше, краще з клавішею Windows: такі займають рідше.</td></tr>" +
			"<tr><td>Записалася тиша</td><td>Мікрофон не той або приглушений. Відкрийте вкладку «Мікрофон», подивіться на індикатор рівня й натисніть «Перевірити мікрофон».</td></tr>" +
			"<tr><td>Перше диктування прийшло пізніше звичайного</td><td>Модель завантажується в памʼять під час першого звернення після запуску, а також після вивантаження — кнопкою «Вивантажити», значком у рядку моделі або налаштуванням «Вивантажувати моделі під час простою». Запис при цьому починається одразу, і текст зʼявиться, щойно модель завантажиться. Якщо затримка заважає, поставте «Вивантажувати моделі під час простою» на вкладці «Моделі» на «не вивантажувати».</td></tr>" +
			"<tr><td>Модель не встановлено</td><td>«Стан» і рядок унизу вікна кажуть, для якої мови немає моделі. Завантажте її на вкладці «Моделі» або виберіть для цієї мови іншу встановлену модель на вкладці «Мови».</td></tr>" +
			"<tr><td>Переклад субтитрів не йде</td><td>Під заголовком «Переклад» на вкладці «Субтитри й переклад» один рядок каже чому: модель перекладу чи мовний пакет не завантажені або ще завантажуються, зовнішній сервер не налаштований або мова перекладу збігається з мовою мовлення. Завантажте те, чого бракує, налаштуйте сервер або виберіть іншого перекладача; сама програма перекладача не змінює. Памʼятайте, що «Зовнішній сервер» надсилає кожну розпізнану фразу на свою адресу.</td></tr>" +
			"<tr><td>Написано «Розпізнавання недоступне»</td><td>Вибрано розпізнавання на іншому комп'ютері, а адресу не задано. Впишіть адресу або поверніться до варіанта «На цьому комп’ютері».</td></tr>" +
			"<tr><td>Постобробка нічого не змінює</td><td>Не позначено жодного промпту, не вибрано модель або зовнішній сервер не відповідає. Причину написано на самій вкладці, поруч із вимикачем.</td></tr>" +
			"<tr><td>Текст дивний, слова замінено</td><td>Зазирніть на вкладку «Правила»: найімовірніше, спрацювала заміна або голосова команда.</td></tr>" +
			"<tr><td>Нічого з переліченого</td><td>«Система» → «Відкрити лог». Застосунок пише про себе все, і причину зазвичай описано словами.</td></tr>" +
			"</table>" +
			"<p class=\"hdim\" style=\"margin-top:16px\">Не знайшли відповіді? Напишіть на пошту з вкладки «Контакти» або запишіть помилку в репозиторії. І те, й інше читає автор.</p>",
		"S_WIZ_HELLO":      "Дві хвилини на налаштування",
		"S_WIZ_HELLO_TEXT": "{app} перетворює голос на текст просто в позиції курсора: затиснули сполучення клавіш, сказали фразу, відпустили — текст на місці. Усе рахується на вашому комп'ютері, звук нікуди не йде.",
		"S_WIZ_LATER":      "Усе, що ми зараз оберемо, потім змінюється в налаштуваннях.",
		"S_WIZ_MODEL_TEXT": "Модель під вашу мову добирається сама й завантажується у фоні.",
		"S_WIZ_PICKED":     "Дібрана для мови: %s",
		"S_WIZ_DL_BG":      "Завантажується у фоні, можна йти далі",
		"S_WIZ_DL_FAIL":    "Завантаження перервалося: %s",
		"S_WIZ_RETRY":      "Спробувати знову",
		"S_WIZ_TRY_DL":     "Модель ще завантажується (%d%%). Поле оживе, щойно вона буде готова.",
		"S_WIZ_TRY_LOAD":   "Завантажую модель…",
		"S_WIZ_TRY_LIVE":   "З моделлю %s слова з'являються на смужці, поки ви ще говорите.",
		"S_WIZ_DONE_DL":    "Модель ще завантажується. Диктування запрацює саме, щойно модель буде на місці.",
		"S_WIZ_INPUT_TEXT": "Це сполучення ви триматимете під час мовлення. Скажіть щось і перевірте, що смужка рівня рухається.",
		"S_WIZ_T_TRY":      "Проба",
		"S_WIZ_TRY_PH":     "текст з'явиться тут",
		"S_WIZ_T_DONE":     "Готово",
		"S_WIZ_DONE_TEXT":  "{app} живе у треї: лівий клік по значку — налаштування, правий — меню. Диктувати можна в будь-якому вікні, де є курсор введення.",
		"S_AUTORUN":        "Запускати разом із Windows",
		"S_AUTORUN_SUB":    "Запис в автозапуску поточного користувача",
		"S_WIZ_SKIP":       "Пропустити",
		"S_WIZ_BACK":       "Назад",
		"S_WIZ_NEXT":       "Далі",
		"S_WIZ_FINISH":     "Завершити",
		"S_WIZ_WAIT":       "Чекаю на першу фразу…",
		"S_WIZ_HEARD":      "Почув:",
		"S_WIZ_HAVE":       "Усе потрібне вже завантажено",
		"S_WIZ_TRY_TEXT":   "Поставте курсор у поле нижче, затисніть %s, скажіть фразу й відпустіть.",
	}
}
