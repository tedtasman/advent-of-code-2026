program Two;

var
    F:              file of char;
    Current:        char;
    Filename:       string;
    Pattern:        string;
    Moves:          integer;
    PatternLength:  integer;
    I:              integer;

function Move(i: integer): integer;

begin
    if (i = PatternLength) then
        Move := 1
    else
        Move := i + 1;
end;


begin
    (*writeln('Enter pattern: ');
    readln(Pattern);*)
    Pattern := 'roygbv';
    
    PatternLength := Length(Pattern);


    writeln('Enter program file name: ');
    readln(Filename);
    
    assign(F, Filename);
    reset(F);
    read(F, Current);
    
    Moves := 0;
    I := 2;
    while not eof(F) do
    begin
        write(Moves, ': ', Current, ' -> ', Pattern[I]);
        (*Advance to next program step*)
        if (Pattern[I] = Current) then
        begin
            read(F, Current);
            write('*');
        end;
        (*Record move, step pattern*)
        Moves := Moves + 1;
        I := Move(I);
        writeln('');
    end;
    writeln('Moves: ', Moves);
    close(F);
end.

