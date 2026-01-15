export type Language = 'en' | 'fr';

export interface Translations {
  // App Header
  appName: string;
  
  // Control Ribbon
  targetPrinter: string;
  selectPrinter: string;
  printerProperties: string;
  batchProgress: string;
  filesCount: string;
  addFiles: string;
  addFolder: string;
  appSettings: string;
  startPrint: string;
  stopPrint: string;
  
  // Queue Table Columns
  status: string;
  type: string;
  name: string;
  location: string;
  copies: string;
  pages: string;
  size: string;
  date: string;
  selectAll: string;
  
  // Status Values
  statusPending: string;
  statusPrinting: string;
  statusDone: string;
  statusError: string;
  statusQueued: string;
  
  // Settings Dialog
  settings: string;
  settingsDescription: string;
  general: string;
  converters: string;
  about: string;
  close: string;
  
  // General Settings
  generalSettings: string;
  generalSettingsDescription: string;
  language: string;
  selectLanguage: string;
  
  // Converter Settings
  fileTypeConverters: string;
  searchFileTypes: string;
  selectConverter: string;
  loadingConverters: string;
  noMatchingFileTypes: string;
  noConvertersAvailable: string;
  
  // About
  aboutDescription: string;
  version: string;
  framework: string;
  
  // Print Report Dialog
  printJobReport: string;
  printingCompleted: string;
  totalFiles: string;
  successfullyPrinted: string;
  failed: string;
  resetStatus: string;
  clearPrinted: string;
  clearAll: string;
  
  // Messages & Alerts
  pleasSelectPrinterFirst: string;
  failedToLoadPrinters: string;
  failedToLoadQueue: string;
  failedToAddFiles: string;
  failedToAddFolder: string;
  failedToStartPrinting: string;
  failedToStopPrinting: string;
  failedToClearPrinted: string;
  failedToResetStatus: string;
  failedToClearQueue: string;
  failedToLoadConverters: string;
  failedToSetConverter: string;
  
  // Queue Table
  dragAndDropFiles: string;
  dropFilesHere: string;
  foldersWillBeScanned: string;
  dropZoneLabel: string;
  fileQueue: string;
  resizeColumn: string;
  processingFiles: string;
  pleaseWait: string;
  
  // Context Menu
  printItem: string;
  removeSelectedItems: string;
  removePrintedItems: string;
  clearList: string;
  resetItemStatuses: string;
  insertFiles: string;
  showHideColumns: string;
  
  // Theme Tooltips
  themeLightMode: string;
  themeDarkMode: string;
  themeSystemMode: string;
}

export const translations: Record<Language, Translations> = {
  en: {
    // App Header
    appName: 'PrintReactor',
    
    // Control Ribbon
    targetPrinter: 'Target Printer',
    selectPrinter: 'Select Printer...',
    printerProperties: 'Printer Properties',
    batchProgress: 'Batch Progress',
    filesCount: 'Files',
    addFiles: 'Add Files',
    addFolder: 'Add Folder',
    appSettings: 'App Settings',
    startPrint: 'Start Print',
    stopPrint: 'Stop Print',
    
    // Queue Table Columns
    status: 'Status',
    type: 'Type',
    name: 'Name',
    location: 'Location',
    copies: 'Copies',
    pages: 'Pages',
    size: 'Size',
    date: 'Date',
    selectAll: 'Select all',
    
    // Status Values
    statusPending: 'Pending',
    statusPrinting: 'Printing',
    statusDone: 'Done',
    statusError: 'Error',
    statusQueued: 'Queued',
    
    // Settings Dialog
    settings: 'Settings',
    settingsDescription: 'Configure PrintReactor preferences and options',
    general: 'General',
    converters: 'Converters',
    about: 'About',
    close: 'Close',
    
    // General Settings
    generalSettings: 'General Settings',
    generalSettingsDescription: 'Configure language and application preferences',
    language: 'Language',
    selectLanguage: 'Select Language',
    
    // Converter Settings
    fileTypeConverters: 'File Type Converters',
    searchFileTypes: 'Search file types...',
    selectConverter: 'Select converter...',
    loadingConverters: 'Loading converters...',
    noMatchingFileTypes: 'No matching file types found',
    noConvertersAvailable: 'No converters available',
    
    // About
    aboutDescription: 'Batch printing made easy',
    version: 'Version',
    framework: 'Framework',
    
    // Print Report Dialog
    printJobReport: 'Print Job Report',
    printingCompleted: 'Printing completed. Here is the summary of the job.',
    totalFiles: 'Total Files',
    successfullyPrinted: 'Successfully Printed',
    failed: 'Failed',
    resetStatus: 'Reset Status',
    clearPrinted: 'Clear Printed',
    clearAll: 'Clear All',
    
    // Messages & Alerts
    pleasSelectPrinterFirst: 'Please select a printer first',
    failedToLoadPrinters: 'Failed to load printers',
    failedToLoadQueue: 'Failed to load queue',
    failedToAddFiles: 'Failed to add files',
    failedToAddFolder: 'Failed to add folder',
    failedToStartPrinting: 'Failed to start printing',
    failedToStopPrinting: 'Failed to stop printing',
    failedToClearPrinted: 'Failed to clear printed items',
    failedToResetStatus: 'Failed to reset status',
    failedToClearQueue: 'Failed to clear queue',
    failedToLoadConverters: 'Failed to load converter preferences',
    failedToSetConverter: 'Failed to set converter preference',
    
    // Queue Table
    dragAndDropFiles: 'Drag and drop files here to start',
    dropFilesHere: 'Drop files or folders here',
    foldersWillBeScanned: 'Folders will be recursively scanned',
    dropZoneLabel: 'Drop zone',
    fileQueue: 'File Queue',
    resizeColumn: 'Resize column',
    processingFiles: 'Processing files...',
    pleaseWait: 'Please wait',
    
    // Context Menu
    printItem: 'Print Item',
    removeSelectedItems: 'Remove Selected Items',
    removePrintedItems: 'Remove Printed Items',
    clearList: 'Clear List',
    resetItemStatuses: 'Reset Item Statuses',
    insertFiles: 'Insert Files...',
    showHideColumns: 'Show/Hide Columns',
    
    // Theme Tooltips
    themeLightMode: 'Light mode',
    themeDarkMode: 'Dark mode',
    themeSystemMode: 'System theme',
  },
  fr: {
    // App Header
    appName: 'PrintReactor',
    
    // Control Ribbon
    targetPrinter: 'Imprimante Cible',
    selectPrinter: 'Sélectionner l\'imprimante...',
    printerProperties: 'Propriétés de l\'imprimante',
    batchProgress: 'Progression du Lot',
    filesCount: 'Fichiers',
    addFiles: 'Ajouter des Fichiers',
    addFolder: 'Ajouter un Dossier',
    appSettings: 'Paramètres',
    startPrint: 'Démarrer l\'impression',
    stopPrint: 'Arrêter l\'impression',
    
    // Queue Table Columns
    status: 'Statut',
    type: 'Type',
    name: 'Nom',
    location: 'Emplacement',
    copies: 'Copies',
    pages: 'Pages',
    size: 'Taille',
    date: 'Date',
    selectAll: 'Tout sélectionner',
    
    // Status Values
    statusPending: 'En attente',
    statusPrinting: 'Impression',
    statusDone: 'Terminé',
    statusError: 'Erreur',
    statusQueued: 'En file d\'attente',
    
    // Settings Dialog
    settings: 'Paramètres',
    settingsDescription: 'Configurer les préférences et options de PrintReactor',
    general: 'Général',
    converters: 'Convertisseurs',
    about: 'À propos',
    close: 'Fermer',
    
    // General Settings
    generalSettings: 'Paramètres Généraux',
    generalSettingsDescription: 'Configurer la langue et les préférences de l\'application',
    language: 'Langue',
    selectLanguage: 'Sélectionner la Langue',
    
    // Converter Settings
    fileTypeConverters: 'Convertisseurs de Type de Fichier',
    searchFileTypes: 'Rechercher des types de fichiers...',
    selectConverter: 'Sélectionner un convertisseur...',
    loadingConverters: 'Chargement des convertisseurs...',
    noMatchingFileTypes: 'Aucun type de fichier correspondant',
    noConvertersAvailable: 'Aucun convertisseur disponible',
    
    // About
    aboutDescription: 'Impression par lot simplifiée',
    version: 'Version',
    framework: 'Framework',
    
    // Print Report Dialog
    printJobReport: 'Rapport d\'Impression',
    printingCompleted: 'Impression terminée. Voici le résumé du travail.',
    totalFiles: 'Fichiers Totaux',
    successfullyPrinted: 'Imprimés avec Succès',
    failed: 'Échoué',
    resetStatus: 'Réinitialiser le Statut',
    clearPrinted: 'Effacer Imprimés',
    clearAll: 'Tout Effacer',
    
    // Messages & Alerts
    pleasSelectPrinterFirst: 'Veuillez d\'abord sélectionner une imprimante',
    failedToLoadPrinters: 'Échec du chargement des imprimantes',
    failedToLoadQueue: 'Échec du chargement de la file d\'attente',
    failedToAddFiles: 'Échec de l\'ajout des fichiers',
    failedToAddFolder: 'Échec de l\'ajout du dossier',
    failedToStartPrinting: 'Échec du démarrage de l\'impression',
    failedToStopPrinting: 'Échec de l\'arrêt de l\'impression',
    failedToClearPrinted: 'Échec de l\'effacement des éléments imprimés',
    failedToResetStatus: 'Échec de la réinitialisation du statut',
    failedToClearQueue: 'Échec de l\'effacement de la file d\'attente',
    failedToLoadConverters: 'Échec du chargement des préférences de convertisseur',
    failedToSetConverter: 'Échec de la définition de la préférence de convertisseur',
    
    // Queue Table
    dragAndDropFiles: 'Glissez et déposez des fichiers ici pour commencer',
    dropFilesHere: 'Déposez les fichiers ou dossiers ici',
    foldersWillBeScanned: 'Les dossiers seront analysés récursivement',
    dropZoneLabel: 'Zone de dépôt',
    fileQueue: 'File d\'attente de fichiers',
    resizeColumn: 'Redimensionner la colonne',
    processingFiles: 'Traitement des fichiers...',
    pleaseWait: 'Veuillez patienter',    
    // Context Menu
    printItem: 'Imprimer l\'élément',
    removeSelectedItems: 'Supprimer les Éléments Sélectionnés',
    removePrintedItems: 'Supprimer les Éléments Imprimés',
    clearList: 'Effacer la Liste',
    resetItemStatuses: 'Réinitialiser les Statuts',
    insertFiles: 'Insérer des Fichiers...',
    showHideColumns: 'Afficher/Masquer les Colonnes',
    
    // Theme Tooltips
    themeLightMode: 'Mode clair',
    themeDarkMode: 'Mode sombre',
    themeSystemMode: 'Thème système',
  },
};

export function getTranslation(lang: Language): Translations {
  return translations[lang];
}
