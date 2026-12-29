What the installer, rodeo-cli's `rodeo player setup`, is to put on a lab host. It
started as that command's output (rodeo-cli 6bd1699, profile virt-rodeo), and
differs in two things: the terminal and the files are one service, on port 7682,
and `machines` names the lab's other machines.
`@OUT@` is the folder of the test run. Keep these files and the installer alike.
