console.log("sanctum is on !");

const notepad = document.getElementById('notepad');

// load notes when opening app
window.addEventListener('load', async () => {
  try {
    const saved = await window.go.main.App.LoadNote();
    if (saved) {
      notepad.value = saved;
    }
  } catch (err) {
    console.log("there is no notes");
  }
});

// auto save with debounce 1s
let saveTimeout;
notepad.addEventListener('input', () => {
  clearTimeout(saveTimeout);
  saveTimeout = setTimeout(async () => {
    try {
      await window.go.main.App.SaveNote(notepad.value);
      console.log("saved successfully");
    } catch (err) {
      console.log("failed to saved:", err);
    }
  }, 1000);
});